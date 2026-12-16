package kir

import (
	"strings"
	"testing"
)

func TestTextForwardBoundaries(t *testing.T) {
	ref := func(name string) Expression { return Expression{Op: "variable", Type: TypeString, Name: name} }
	for _, tc := range []string{"plain", "reordered", "alias", "borrow", "effect", "snapshot", "statements",
		"foreign", "throws", "koichiro", "contracts", "annotations", "generic", "other"} {
		t.Run(tc, func(t *testing.T) {
			op := Expression{Op: "string-strip-prefix", Type: TypeString, Arguments: []Expression{ref("a"), ref("b")}}
			f := Function{Name: "peel", Result: TypeString, Body: []Statement{ownedReturn(op)},
				Parameters: []Value{{Name: "a", Type: TypeString, Ownership: OwnershipValue},
					{Name: "b", Type: TypeString, Ownership: OwnershipValue}}}
			call := Expression{Op: "call", Target: f.Name, Type: TypeString, Arguments: []Expression{ref("x"), ref("y")}}
			switch tc {
			case "reordered":
				op.Arguments[0], op.Arguments[1] = op.Arguments[1], op.Arguments[0]
			case "alias":
				op.Arguments[1] = ref("a")
			case "borrow":
				f.Parameters[0].Ownership = OwnershipBorrow
			case "effect":
				call.Arguments[1] = Expression{Op: "call", Target: "change", Type: TypeString}
			case "snapshot":
				call.SnapshotArguments = true
			case "statements":
				f.Body = append([]Statement{{Op: "defer"}}, f.Body...)
			case "foreign":
				f.ForeignCPP = &ForeignCPP{}
			case "throws":
				f.Throws = true
			case "koichiro":
				f.SourceKoichiro = true
			case "contracts":
				f.MustUseResult = true
			case "annotations":
				f.KoichiroChecks = []string{"spatial"}
			case "generic":
				f.TypeParameters = []TypeParameter{{}}
			case "other":
				f.Body[0].Value.Op = "string-concat"
			}
			got := cppForwardTextCall(call, map[string]Function{f.Name: f})
			if tc == "plain" {
				if got.Op != op.Op || got.Arguments[0].Name != "x" || got.Arguments[1].Name != "y" ||
					f.Body[0].Value.Arguments[0].Name != "a" {
					t.Fatal("incorrect substitution or modified callee", got)
				}
			} else if got.Op != "call" || got.Target != f.Name {
				t.Fatal("call boundary removed", got)
			}
		})
	}
}

func TestTextCaseParameterMove(t *testing.T) {
	for _, op := range []string{"string-upper-ascii", "string-lower-ascii", "string-trim-ascii"} {
		arg := Expression{Op: "variable", Name: "input", Type: TypeString}
		result := Expression{Op: op, Type: TypeString, Arguments: []Expression{arg}}
		bindings := map[string]string{"input": "p0"}
		for _, mode := range []OwnershipMode{OwnershipValue, OwnershipBorrow, OwnershipBorrowMut, ""} {
			f := Function{Body: []Statement{ownedReturn(result)},
				Parameters: []Value{{Name: "input", Type: TypeString, Ownership: mode}}}
			got := cppTextReturnBindings(result, f, bindings)
			code, err := emitCPPExpression(result, got, nil)
			wantMove := mode == OwnershipValue && op != "string-trim-ascii"
			if err != nil || strings.Contains(code, "std::move(p0)") != wantMove || bindings["input"] != "p0" {
				t.Fatal(op, mode, code, err)
			}
			f.Body = append([]Statement{{Op: "defer"}}, f.Body...)
			if cppTextReturnBindings(result, f, bindings)["input"] != "p0" {
				t.Fatal("moved parameter with possible pending readers")
			}
		}
	}
}

func TestTextLiteralDefaultForwarding(t *testing.T) {
	texts := DynamicArrayType(TypeString)
	parts := Value{Name: "items", Type: texts, Ownership: OwnershipValue}
	sep := Value{Name: "sep", Type: TypeString, Ownership: OwnershipValue}
	refs := []Expression{{Op: "variable", Type: texts, Name: parts.Name},
		{Op: "variable", Type: TypeString, Name: sep.Name}}
	join := Expression{Op: "string-join", Type: TypeString, Arguments: refs}
	full := Function{Parameters: []Value{parts, sep}, Result: TypeString, Body: []Statement{ownedReturn(join)}}
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "2e"}
	wrapper := Function{Parameters: []Value{parts}, Result: TypeString, Body: []Statement{
		{Op: "declare", Name: sep.Name, Type: sep.Type, Value: &literal},
		ownedReturn(Expression{Op: "call", Target: "full", Type: TypeString, Arguments: refs}),
	}}
	call := Expression{Op: "call", Target: "short", Type: TypeString,
		Arguments: []Expression{{Op: "variable", Name: "fields", Type: texts}}}
	forward := func() Expression {
		return cppForwardTextCall(call, map[string]Function{"full": full, "short": wrapper})
	}
	got := forward()
	if got.Op != "string-join" || got.Arguments[0].Name != "fields" || got.Arguments[1].Value != "2e" ||
		refs[1].Name != sep.Name {
		t.Fatal("default argument substitution", got)
	}
	full.RequireKoichiro = true
	if forward().Op != "call" {
		t.Fatal("removed checked inner call")
	}
	full.RequireKoichiro = false
	wrapper.Body[1].Value.Target = "short"
	if forward().Op != "call" {
		t.Fatal("recursive default forwarded")
	}
	wrapper.Body[1].Value.Target = "full"
	literal.Op = "call"
	if forward().Op != "call" {
		t.Fatal("forwarded computed default")
	}
}
