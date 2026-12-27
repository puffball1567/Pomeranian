package cppbindings

import (
	"fmt"
	"slices"
	"strings"

	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/kir"
)

// One registration family per owner type. Each successful registration
// receives its own address-stable queue, keyed by the native token.
type cRetainedQueue struct {
	*CEventQueue
	register, state                 string
	owner                           cHandle
	ownerType                       kir.Type
	ownerC, eventC, tokenC, statusC string
	token, status                   kir.Type
	named                           bool
	fields                          []kir.RecordField
}

func validateEventQueue(f CFunction, cb CCallback, seen map[string]bool) error {
	q := cb.Queue
	if len(f.Callbacks) != 1 || len(f.Outputs) != 1 || len(f.Buffers) != 0 || f.Parent != "" ||
		cb.Context == "" || !claimCProjection(seen, q.Owner) {
		return fmt.Errorf("retained queue requires a distinct owner, callback, context and one output token")
	}
	if !cppdefine.IsIdentifier(q.Unregister) || !cppdefine.IsIdentifier(q.Poll) ||
		q.Poll == f.Name || q.Unregister == f.Name || q.Unregister == q.Poll {
		return fmt.Errorf("retained queue requires distinct register, unregister and poll names")
	}
	if q.Capacity == 0 || q.Capacity > 4096 || q.ReturnValue == nil || len(q.Fields) == 0 || len(q.Fields) > 32 {
		return fmt.Errorf("retained queue needs capacity 1..4096, returnValue and 1..32 event fields")
	}
	names := map[string]bool{}
	for _, field := range q.Fields {
		if !sourceName(field) || names[field] {
			return fmt.Errorf("invalid or duplicate event field %q", field)
		}
		names[field] = true
	}
	return nil
}

func (g *cGenerator) queueFor(handle cHandle) *cRetainedQueue {
	for _, q := range g.queues {
		if q.owner == handle {
			return q
		}
	}
	return nil
}

func (g *cGenerator) registerQueues() error {
	operations := map[string]bool{}
	for _, f := range g.config.Functions {
		if len(f.Callbacks) == 0 || f.Callbacks[0].Queue == nil {
			continue
		}
		cb := f.Callbacks[0]
		for _, op := range []string{f.Name, cb.Queue.Unregister, cb.Queue.Poll} {
			if operations[op] {
				return fmt.Errorf("overlapping retained operation %s", op)
			}
			operations[op] = true
		}
		q, err := g.retainedQueue(f, cb)
		if err != nil {
			return fmt.Errorf("%s retained queue: %w", f.Name, err)
		}
		if g.queueFor(q.owner) != nil {
			return fmt.Errorf("duplicate queue family for %s", q.owner.Type)
		}
		g.queues = append(g.queues, q)
	}
	return nil
}

func (g *cGenerator) retainedQueue(f CFunction, cb CCallback) (*cRetainedQueue, error) {
	q := &cRetainedQueue{CEventQueue: cb.Queue, register: f.Name, state: "queue_" + f.Name}
	if len(g.index.functions[q.Poll]) != 0 || g.index.typedefs[q.Poll].Name != "" || g.index.variables[q.Poll].Name != "" {
		return nil, fmt.Errorf("poll name %q conflicts with a C declaration", q.Poll)
	}
	for _, handle := range g.handles {
		if handle.Type == q.Poll || "has"+handle.Type == q.Poll || handle.Release == f.Name || handle.Release == q.Unregister {
			return nil, fmt.Errorf("retained operation conflicts with handle %s", handle.Type)
		}
	}
	if g.contracts.allocates(f.Name) || g.contracts.allocates(q.Unregister) ||
		slices.ContainsFunc(g.config.Functions, func(other CFunction) bool { return other.Name == q.Unregister }) {
		return nil, fmt.Errorf("registration and removal need dedicated non-allocator functions")
	}
	reg, err := g.cFunctionWithoutArrayMinimums(f.Name)
	if err != nil {
		return nil, err
	}
	remove, err := g.cFunctionWithoutArrayMinimums(q.Unregister)
	if err != nil {
		return nil, err
	}
	p, u := cParameters(reg), cParameters(remove)
	if (len(p) != 4 && len(p) != 5) || len(u) != 2 || p[0].Name != q.Owner || p[len(p)-3].Name != cb.Pointer || p[len(p)-2].Name != cb.Context || p[len(p)-1].Name != f.Outputs[0] {
		return nil, fmt.Errorf("expected (owner, [name,] callback, context, token*) and unregister(owner, token)")
	}
	q.named = len(p) == 5
	for _, fn := range []cNode{reg, remove} {
		spelling, _, _ := strings.Cut(fn.Type.Qual, "(")
		t, err := g.index.resolve(spelling)
		if bits, _ := cIntegerWidth(t); err != nil || bits == 0 || q.status != "" && q.status != cScalarTypes[t.base] {
			return nil, fmt.Errorf("register and unregister must return matching integer statuses")
		}
		q.status = cScalarTypes[t.base]
		q.statusC = g.native(q.status)
	}
	owner, err := g.index.resolve(p[0].Type.Qual)
	handle, object, ok := g.handle(owner)
	if err != nil || !ok || owner.constant {
		return nil, fmt.Errorf("owner must be a mutable @allocator handle")
	}
	q.owner, q.ownerType, q.ownerC = handle, object, g.spelling(owner)
	token, err := g.index.resolve(p[len(p)-1].Type.Qual)
	if err != nil || token.stars != 1 || token.constant {
		return nil, fmt.Errorf("expected mutable integer token pointer")
	}
	token.stars = 0
	if bits, _ := cIntegerWidth(token); bits == 0 {
		return nil, fmt.Errorf("expected integer registration token")
	}
	q.token, q.tokenC = cScalarTypes[token.base], g.spelling(token)
	require := func(fn string, params []cNode, i int, expected cType, effect string) error {
		t, err := g.index.resolve(params[i].Type.Qual)
		if err != nil || t != expected {
			return fmt.Errorf("unexpected %s parameter %d type", fn, i+1)
		}
		actual, err := g.contracts.parameterEffect(fn, i, params[i].Name)
		if err != nil || actual != effect {
			return fmt.Errorf("unexpected ownership for %s parameter %d (expected %q)", fn, i+1, effect)
		}
		return nil
	}
	if err := require(f.Name, p, 0, owner, "borrow"); err != nil {
		return nil, err
	}
	if q.named {
		if err := require(f.Name, p, 1, cType{base: "char", constant: true, stars: 1}, "borrow"); err != nil {
			return nil, err
		}
	}
	if err := require(q.Unregister, u, 0, owner, "borrow"); err != nil {
		return nil, err
	}
	if err := require(q.Unregister, u, 1, token, ""); err != nil {
		return nil, err
	}
	token.stars = 1
	if err := require(f.Name, p, len(p)-1, token, "borrow"); err != nil {
		return nil, err
	}
	// The address escapes the registration call. A call-only borrow or
	// ownership transfer annotation on user_data would contradict that.
	if err := require(f.Name, p, len(p)-2, cType{base: "void", stars: 1}, ""); err != nil {
		return nil, err
	}
	if effect, err := g.contracts.parameterEffect(f.Name, len(p)-3, cb.Pointer); err != nil || effect != "" {
		return nil, fmt.Errorf("conflicting retained callback ownership")
	}
	return q, g.retainedEvent(q, p[len(p)-3].Type, owner)
}

func (g *cGenerator) retainedEvent(q *cRetainedQueue, signature discoveryType, owner cType) error {
	spelling := signature.Desugared
	if spelling == "" {
		spelling = signature.Qual
	}
	result, params, ok := strings.Cut(spelling, "(*)(")
	params, closed := strings.CutSuffix(params, ")")
	args := strings.Split(params, ",")
	if !ok || !closed || len(args) != 3 {
		return fmt.Errorf("expected callback(owner, const Event*, void*)")
	}
	out, e0 := g.index.resolve(result)
	parent, e1 := g.index.resolve(args[0])
	event, e2 := g.index.resolve(args[1])
	context, e3 := g.index.resolve(args[2])
	if e0 != nil || e1 != nil || e2 != nil || e3 != nil || out != (cType{base: "unsigned int"}) || parent != owner ||
		context != (cType{base: "void", stars: 1}) || event.stars != 1 || !event.constant || !strings.HasPrefix(event.base, "struct ") {
		return fmt.Errorf("expected uint32_t callback(owner, const Event*, void*)")
	}
	q.eventC = g.spelling(event)
	fields := g.index.tags[event.base].Inner
	for _, name := range q.Fields {
		i := slices.IndexFunc(fields, func(field cNode) bool { return field.Kind == "FieldDecl" && field.Name == name })
		if i < 0 || fields[i].Bitfield {
			return fmt.Errorf("missing or unsupported event field %q", name)
		}
		t, err := g.index.resolve(fields[i].Type.Qual)
		typ, ok := cScalarTypes[t.base]
		if err != nil || t.stars != 0 || !ok {
			return fmt.Errorf("event field %q must be scalar", name)
		}
		q.fields = append(q.fields, kir.RecordField{Name: name, Type: typ})
	}
	return nil
}
