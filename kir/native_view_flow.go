package kir

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
)

// validateNativeViews checks that every std::span is used only while its
// origin container is alive and has not run an operation that may have
// invalidated it. The analysis is a may-analysis over the structured body:
// a view is dead after a statement when it is dead on any path reaching it.
//
// Views stay inside the function that creates them: they cannot be
// parameters, results, aggregate members, call arguments or returned values,
// and only named local containers can be origins.
func validateNativeViews(function Function) error {
	if !functionUsesNativeViews(function) {
		return nil
	}
	if typeContainsNativeSpan(function.Result) {
		return fmt.Errorf("std::span cannot be returned from %s; a view must not outlive its container", function.Name)
	}
	for _, p := range function.Parameters {
		if typeContainsNativeSpan(p.Type) {
			return fmt.Errorf("std::span parameters are not supported; create the view in the function that owns the container")
		}
	}
	a := nativeViewAnalysis{containers: map[string]nativeViewContainer{}}
	state := nativeViewState{}
	_, err := a.block(function.Body, state, true)
	return err
}

func functionUsesNativeViews(f Function) bool {
	found := typeContainsNativeSpan(f.Result)
	for _, p := range f.Parameters {
		found = found || typeContainsNativeSpan(p.Type)
	}
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			found = found || typeContainsNativeSpan(s.Type)
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	visit(f.Body)
	walkStatementExpressions(f.Body, func(e Expression) {
		found = found || nativeViewOperation(e.Op) || typeContainsNativeSpan(e.Type)
	})
	return found
}

func typeContainsNativeSpan(t Type) bool {
	return strings.Contains(string(t), nativeSpanPrefix)
}

type nativeViewContainer struct {
	vector   bool // std::vector; otherwise std::array
	readOnly bool
}

// view name -> state. Origins is a sorted set: a view assigned on different
// paths may refer to either container.
type nativeView struct {
	origins []string
	dead    string // the operation that may have invalidated the view
}

type nativeViewState map[string]nativeView

func (s nativeViewState) clone() nativeViewState { return maps.Clone(s) }

func joinNativeViews(states ...nativeViewState) nativeViewState {
	out := nativeViewState{}
	for _, state := range states {
		if state == nil {
			continue
		}
		for name, view := range state {
			prior, ok := out[name]
			if !ok {
				out[name] = view
				continue
			}
			origins := append(slices.Clone(prior.origins), view.origins...)
			sort.Strings(origins)
			prior.origins = slices.Compact(origins)
			if prior.dead == "" {
				prior.dead = view.dead
			}
			out[name] = prior
		}
	}
	return out
}

func equalNativeViews(a, b nativeViewState) bool {
	if len(a) != len(b) {
		return false
	}
	for name, view := range a {
		other, ok := b[name]
		if !ok || (view.dead == "") != (other.dead == "") || !slices.Equal(view.origins, other.origins) {
			return false
		}
	}
	return true
}

type nativeViewAnalysis struct {
	containers map[string]nativeViewContainer
	// Exit states of break and continue, collected per enclosing construct.
	breaks    []*[]nativeViewState
	continues []*[]nativeViewState
}

// block analyzes statements in order. It returns nil when every path ends
// in a return, trap or loop jump. At the end of the block, containers
// declared in it are destroyed and views declared in it go out of scope.
func (a *nativeViewAnalysis) block(body []Statement, state nativeViewState, top bool) (nativeViewState, error) {
	var declaredViews, declaredContainers []string
	for _, s := range body {
		if state == nil {
			break
		}
		if s.Op == "declare" {
			if isNativeSpan(s.Type) {
				declaredViews = append(declaredViews, s.Name)
			} else if nativeViewOrigin(s.Type) {
				declaredContainers = append(declaredContainers, s.Name)
			}
		}
		next, err := a.statement(s, state)
		if err != nil {
			return nil, err
		}
		state = next
	}
	if state == nil || top {
		return state, nil
	}
	for _, name := range declaredContainers {
		state = a.invalidate(state, name, "the end of the scope of "+name)
		delete(a.containers, name)
	}
	for _, name := range declaredViews {
		delete(state, name)
	}
	return state, nil
}

func nativeViewOrigin(t Type) bool {
	if element, ok := DynamicArrayInfo(t); ok {
		return nativeViewElement(element)
	}
	_, element, ok := ArrayInfo(t)
	return ok && nativeViewElement(element)
}

func (a *nativeViewAnalysis) invalidate(state nativeViewState, container, operation string) nativeViewState {
	var out nativeViewState
	for name, view := range state {
		if view.dead == "" && slices.Contains(view.origins, container) {
			if out == nil {
				out = state.clone()
			}
			view.dead = operation
			out[name] = view
		}
	}
	if out == nil {
		return state
	}
	return out
}

func (a *nativeViewAnalysis) statement(s Statement, state nativeViewState) (nativeViewState, error) {
	switch s.Op {
	case "declare", "assign":
		if isNativeSpan(s.Type) {
			return a.bindView(s, state)
		}
		if typeContainsNativeSpan(s.Type) {
			return nil, fmt.Errorf("std::span cannot be stored in arrays, records or other aggregates")
		}
		next, err := a.operands(s, state)
		if err != nil {
			return nil, err
		}
		if s.Op == "declare" && nativeViewOrigin(s.Type) {
			_, vector := DynamicArrayInfo(s.Type)
			a.containers[s.Name] = nativeViewContainer{vector: vector, readOnly: s.ReadOnly}
		} else if c, ok := a.containers[s.Name]; ok && s.Op == "assign" && c.vector {
			// [vector.cons]: assignment replaces the elements and may
			// reallocate. std::array assignment copies element-wise and
			// keeps its storage, so views of an array stay valid.
			next = a.invalidate(next, s.Name, "assignment to "+s.Name)
		}
		return next, nil
	case "return", "trap":
		if _, err := a.operands(s, state); err != nil {
			return nil, err
		}
		return nil, nil
	case "break", "continue":
		stack := a.breaks
		if s.Op == "continue" {
			stack = a.continues
		}
		if len(stack) == 0 {
			return nil, nil
		}
		target := stack[len(stack)-1]
		*target = append(*target, state)
		return nil, nil
	case "if":
		next, err := a.operands(Statement{Condition: s.Condition}, state)
		if err != nil {
			return nil, err
		}
		then, err := a.block(s.Then, next.clone(), false)
		if err != nil {
			return nil, err
		}
		otherwise, err := a.block(s.Else, next.clone(), false)
		if err != nil {
			return nil, err
		}
		if then == nil && otherwise == nil {
			return nil, nil
		}
		return joinNativeViews(then, otherwise), nil
	case "block":
		return a.block(s.Body, state, false)
	case "defer":
		var found bool
		walkStatementExpressions(s.Body, func(e Expression) {
			found = found || isNativeSpan(e.Type) || nativeViewOperation(e.Op)
		})
		if found {
			return nil, fmt.Errorf("deferred statements cannot use std::span or mapped std::vector members")
		}
		return a.operands(s, state)
	}
	if len(s.Body) != 0 || len(s.Then) != 0 || len(s.Else) != 0 || len(s.Post) != 0 || len(s.Cases) != 0 {
		return a.repeat(s, state)
	}
	return a.operands(s, state)
}

// repeat analyzes loops, switches and other nested constructs as a body that
// may run zero or more times, until the state at its head is stable.
func (a *nativeViewAnalysis) repeat(s Statement, state nativeViewState) (nativeViewState, error) {
	head := state
	var breaks []nativeViewState
	for iteration := 0; ; iteration++ {
		if iteration > 64 {
			return nil, fmt.Errorf("std::span flow analysis did not converge")
		}
		var b, c []nativeViewState
		a.breaks = append(a.breaks, &b)
		a.continues = append(a.continues, &c)
		ends := []nativeViewState{head}
		current, err := a.operands(Statement{Condition: s.Condition, Value: s.Value}, head)
		if err == nil {
			ends = append(ends, current)
			for _, body := range [][]Statement{s.Body, s.Then, s.Else} {
				var end nativeViewState
				end, err = a.block(body, current.clone(), false)
				if err != nil {
					break
				}
				ends = append(ends, end)
			}
			for _, sc := range s.Cases {
				if err != nil {
					break
				}
				var end nativeViewState
				end, err = a.block(sc.Body, joinNativeViews(ends...), false)
				ends = append(ends, end)
			}
		}
		a.breaks = a.breaks[:len(a.breaks)-1]
		a.continues = a.continues[:len(a.continues)-1]
		if err != nil {
			return nil, err
		}
		ends = append(ends, c...)
		if len(s.Post) != 0 {
			post, err := a.block(s.Post, joinNativeViews(ends...), false)
			if err != nil {
				return nil, err
			}
			ends = append(ends, post)
		}
		breaks = append(breaks, b...)
		next := joinNativeViews(ends...)
		if equalNativeViews(next, head) {
			return joinNativeViews(append(breaks, next)...), nil
		}
		head = next
	}
}

// bindView handles a declaration or assignment of a std::span local.
func (a *nativeViewAnalysis) bindView(s Statement, state nativeViewState) (nativeViewState, error) {
	if s.Value == nil {
		return nil, fmt.Errorf("std::span %s requires an initializer", s.Name)
	}
	var origins []string
	switch s.Value.Op {
	case "cpp-span-new":
		source := s.Value.Arguments[0].Name
		container, ok := a.containers[source]
		if !ok {
			return nil, fmt.Errorf("std::span requires a local std::vector or std::array declared in this function")
		}
		if container.readOnly {
			return nil, fmt.Errorf("std::span with mutable elements requires a mutable container: %s", source)
		}
		origins = []string{source}
	case "variable":
		view, ok := state[s.Value.Name]
		if !ok {
			return nil, fmt.Errorf("std::span %s requires a std::span in scope", s.Name)
		}
		if view.dead != "" {
			return nil, nativeViewDeadError(s.Value.Name, view)
		}
		origins = view.origins
	default:
		return nil, fmt.Errorf("std::span %s must be initialized from a container or another std::span", s.Name)
	}
	if s.Op == "assign" {
		if _, ok := state[s.Name]; !ok {
			return nil, fmt.Errorf("std::span %s is not in scope", s.Name)
		}
	}
	next := state.clone()
	next[s.Name] = nativeView{origins: origins}
	return next, nil
}

func nativeViewDeadError(name string, view nativeView) error {
	return fmt.Errorf("std::span %s is used after %s may have invalidated it; create the view again after that operation", name, view.dead)
}

// operands checks every view use in the statement's expressions against the
// incoming state, then applies the statement's container effects. A view
// whose origin is invalidated in the same statement is rejected because C++
// does not fix the evaluation order of the operands.
func (a *nativeViewAnalysis) operands(s Statement, state nativeViewState) (nativeViewState, error) {
	type effect struct{ container, operation string }
	var effects []effect
	used := map[string]bool{}
	var visit func(e Expression, position string) error
	visit = func(e Expression, position string) error {
		if isNativeSpan(e.Type) && e.Op == "variable" {
			if position != "span-operand" {
				return fmt.Errorf("std::span %s can only be indexed, sized or copied into another std::span local", e.Name)
			}
			view, ok := state[e.Name]
			if !ok {
				return fmt.Errorf("std::span %s is not in scope", e.Name)
			}
			if view.dead != "" {
				return nativeViewDeadError(e.Name, view)
			}
			used[e.Name] = true
			return nil
		}
		if typeContainsNativeSpan(e.Type) {
			return fmt.Errorf("std::span values cannot be stored, passed or returned")
		}
		if e.Op == "variable" {
			if c, ok := a.containers[e.Name]; ok && c.vector && position != "vector-observer" {
				// The binding may be copied, moved, passed by mutable
				// reference or replaced; treat it as an invalidating use.
				effects = append(effects, effect{e.Name, "a use of " + e.Name + " that may modify it"})
			}
			return nil
		}
		for i, argument := range e.Arguments {
			child := ""
			switch {
			case i == 0 && (e.Op == "cpp-span-read" || e.Op == "cpp-span-write" || e.Op == "cpp-span-size"):
				child = "span-operand"
			case i == 0 && e.Op == "std-vector-member" && argument.Op == "variable":
				if member := nativeVectorMembers[e.Operator]; member.invalidates {
					if c, ok := a.containers[argument.Name]; ok && c.readOnly {
						return fmt.Errorf("std::vector::%s requires a mutable vector: %s", e.Operator, argument.Name)
					}
					effects = append(effects, effect{argument.Name, argument.Name + "." + e.Operator + "()"})
				}
				child = "vector-observer"
			case i == 0 && e.Op == "cpp-span-new":
				// Creating a std::span directly in an expression would make
				// a temporary view; only span locals are tracked.
				return fmt.Errorf("std::span must be stored in a local before use")
			}
			if err := visit(argument, child); err != nil {
				return err
			}
		}
		return nil
	}
	var err error
	visitStatementOperands(s, func(e Expression) {
		if err == nil {
			err = visit(e, "")
		}
	})
	if err != nil {
		return nil, err
	}
	if s.Op == "array-set" || s.Op == "array-update" || s.Op == "value-set" || s.Op == "value-update" {
		if c, ok := a.containers[s.Name]; ok && c.vector {
			effects = append(effects, effect{s.Name, "a write to " + s.Name})
		}
	}
	next := state
	for _, fx := range effects {
		for name := range used {
			if slices.Contains(state[name].origins, fx.container) {
				return nil, fmt.Errorf("std::span %s and %s are evaluated in one expression; split them into separate statements", name, fx.operation)
			}
		}
		next = a.invalidate(next, fx.container, fx.operation)
	}
	return next, nil
}
