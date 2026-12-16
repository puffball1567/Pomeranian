package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarArrayLifetime(t *testing.T) {
	typ := ArrayType(4, TypeU8)
	encoded := Expression{Op: "bytes-encode-be", Type: typ, Arguments: []Expression{ownedVar("alias", TypeU32)}}
	decoded := Expression{Op: "bytes-decode-le", Type: TypeU32, Arguments: []Expression{ownedVar("bytes", typ)}}
	write := Statement{Op: "array-set", Name: "bytes", Type: typ, Index: ptrExpression(effectConstant(1)),
		Value: ptrExpression(Expression{Op: "constant", Type: TypeU8, Value: "5"})}
	module := func() Module {
		return scalarPair(ownedDeclare("bytes", encoded), write, scalarDelete("other"),
			scalarDelete("alias"), ownedReturn(decoded))
	}
	m := module()
	raw, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	code := string(out)
	copyAt := strings.Index(code, "kir_encode_bytes<std::uint32_t, true>((*l1))")
	releaseAt := strings.LastIndex(code, "delete l1;")
	readAt := strings.Index(code, "kir_decode_bytes<std::uint32_t, false>(l3)")
	if copyAt < 0 || releaseAt <= copyAt || readAt <= releaseAt {
		t.Fatalf("expected copy, release and decode in order: %d %d %d", copyAt, releaseAt, readAt)
	}
	for name, edit := range map[string]func([]Statement){
		"alias":                    func(b []Statement) { b[3].CPPAlias = "lvalue" },
		"new array":                func(b []Statement) { b[3].CPPAlias = cppScalarNew },
		"read after delete":        func(b []Statement) { b[3], b[6] = b[6], b[3] },
		"missing delete":           func(b []Statement) { b[6] = write },
		"index past end":           func(b []Statement) { b[4].Index = ptrExpression(effectConstant(4)) },
		"undefined index function": func(b []Statement) { b[4].Index = ptrExpression(ownedCall("missing", TypeU32)) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := module()
			edit(bad.Functions[0].Body)
			if data, err := EmitCPP(bad); err == nil || len(data) != 0 {
				t.Fatal("invalid array lifetime accepted")
			}
		})
	}
}

func TestCPPScalarArrayGuards(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	for element, want := range scalarValueCases() {
		typ := ArrayType(4, element)
		for _, s := range []Statement{
			ownedDeclare("bytes", ownedVar("src", typ)),
			ownedAssign("bytes", ownedVar("src", typ)),
			{Op: "array-set", Type: typ},
			{Op: "array-update", Type: typ},
		} {
			if got := flow.check(s, nil); (got == nil) != want {
				t.Errorf("unexpected %s for %s: %v", s.Op, typ, got)
			}
		}
	}
	typ := ArrayType(2, TypeU32)
	funcs := map[string]Function{"read": {Throws: true}}
	for _, s := range []Statement{
		{Op: "array-set", Type: typ, Index: ptrExpression(ownedCall("read", TypeU32))},
		{Op: "array-update", Type: typ, Value: ptrExpression(ownedCall("read", TypeU32))},
		ownedDeclare("bytes", ownedCall("read", typ)),
		ownedDeclare("bytes", Expression{Op: "array-map", Type: typ}),
	} {
		if flow.check(s, funcs) == nil {
			t.Errorf("unchecked evaluation of %s before delete", s.Op)
		}
	}
}
