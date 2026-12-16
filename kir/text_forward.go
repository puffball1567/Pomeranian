package kir

import "slices"

// A plain forwarding function can use the text operation's own staging
// instead of copying each string or array into a second value parameter.
// Preserve annotated call boundaries and keep calls with effects intact.
func cppForwardTextCall(e Expression, functions map[string]Function) Expression {
	if e.Op != "call" {
		return e
	}
	f, ok := cppTextForwarder(e, functions)
	if !ok {
		return e
	}
	if len(f.Body) == 1 {
		return cppDirectTextCall(e, f)
	}
	// Default arguments can introduce one local string literal followed
	// by a call to the full-arity wrapper. Inspect only that one level.
	local, ret := f.Body[0], f.Body[1]
	if local.Op != "declare" || local.CPPAlias != "" || local.Type != TypeString ||
		local.Value == nil || local.Value.Op != "string-literal" {
		return e
	}
	full := *ret.Value
	inner, ok := cppTextForwarder(full, functions)
	if !ok || len(full.Arguments) != len(e.Arguments)+1 || full.Type != e.Type {
		return e
	}
	last := full.Arguments[len(e.Arguments)]
	if last.Op != "variable" || last.Name != local.Name || last.Type != local.Type ||
		!cppTextArgumentsMatch(f.Parameters, full.Arguments[:len(e.Arguments)]) {
		return e
	}
	full.Arguments = append(slices.Clone(e.Arguments), *local.Value)
	if op := cppDirectTextCall(full, inner); op.Op != "call" {
		return op
	}
	return e
}

func cppTextForwarder(e Expression, functions map[string]Function) (Function, bool) {
	if e.Op != "call" || e.SnapshotArguments || len(e.TypeArguments) != 0 {
		return Function{}, false
	}
	f, ok := functions[e.Target]
	if !ok || len(f.Body) == 0 || len(f.Body) > 2 || !cppPlainTextFunction(f) || len(f.Parameters) != len(e.Arguments) || f.Result != e.Type {
		return Function{}, false
	}
	ret := f.Body[len(f.Body)-1]
	if ret.Op != "return" || ret.Value == nil {
		return Function{}, false
	}
	if len(f.Body) == 1 && !isTextProcessing(ret.Value.Op) && !isTextTransform(ret.Value.Op) {
		return Function{}, false
	}
	if len(f.Body) == 2 && ret.Value.Op != "call" {
		return Function{}, false
	}
	for i, p := range f.Parameters {
		if p.Ownership != OwnershipValue || e.Arguments[i].Type != p.Type || !cppReadOnlyOperand(e.Arguments[i]) {
			return Function{}, false
		}
	}
	return f, true
}

func cppDirectTextCall(e Expression, f Function) Expression {
	if len(f.Body) != 1 {
		return e
	}
	op := *f.Body[0].Value
	if op.Type != e.Type || !cppTextArgumentsMatch(f.Parameters, op.Arguments) {
		return e
	}
	op.Arguments = e.Arguments
	return op
}

func cppTextArgumentsMatch(params []Value, args []Expression) bool {
	if len(params) != len(args) {
		return false
	}
	for i, ref := range args {
		if ref.Op != "variable" || ref.Name != params[i].Name || ref.Type != params[i].Type {
			return false
		}
	}
	return true
}

// A function consisting only of this return has no deferred readers.
// Transfer its private value parameter to an in-place operation. Arbitrary
// locals, borrowed parameters and operations with other operands stay intact.
func cppTextReturnBindings(e Expression, f Function, bindings map[string]string) map[string]string {
	if len(f.Body) != 1 || f.Body[0].Op != "return" {
		return bindings
	}
	changeCase := len(e.Arguments) == 1 && (e.Op == "string-lower-ascii" || e.Op == "string-upper-ascii")
	if !changeCase && !cppEraseByte(e) {
		return bindings
	}
	arg := e.Arguments[0]
	for _, p := range f.Parameters {
		if arg.Op == "variable" && p.Name == arg.Name && p.Type == TypeString && p.Ownership == OwnershipValue {
			out := copyNames(bindings)
			out[p.Name] = "std::move(" + bindings[p.Name] + ")"
			return out
		}
	}
	return bindings
}

func cppPlainTextFunction(f Function) bool {
	return f.ForeignCPP == nil && !f.Throws && !f.ExportC && !f.RequireKoichiro && !f.SourceKoichiro &&
		!f.hasSourceContracts() && f.KoichiroReview == "" && len(f.KoichiroChecks) == 0 &&
		!f.KoichiroBoxRAII && !f.KoichiroOwnershipOverlay && f.KoichiroContractPackage == nil &&
		len(f.TypeParameters) == 0
}
