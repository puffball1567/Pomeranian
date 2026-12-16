package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarRecordLifetime(t *testing.T) {
	result := integerSafeResultType(TypeU32)
	checked := Expression{Op: "integer-bit-ceil-checked", Type: result, Arguments: []Expression{ownedVar("alias", TypeU32)}}
	read := Expression{Op: "record-field", Name: "value", Type: TypeU32, Arguments: []Expression{ownedVar("copy", result)}}
	m := scalarPair(ownedDeclare("copy", checked), scalarDelete("alias"), scalarDelete("other"), ownedReturn(read))
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	// The second allocation also has an exceptional cleanup of l1.
	copyAt := strings.Index(text, "std::bit_ceil((*l1))")
	releaseAt := strings.LastIndex(text, "delete l1;")
	readAt := strings.Index(text, "return (l3).F1;")
	if copyAt < 0 || releaseAt <= copyAt || readAt <= releaseAt {
		t.Fatalf("expected copy, release, then field read: %d %d %d", copyAt, releaseAt, readAt)
	}
	for name, edit := range map[string]func([]Statement){
		"local alias":          func(body []Statement) { body[3].CPPAlias = "lvalue" },
		"record allocation":    func(body []Statement) { body[3].CPPAlias = cppScalarNew },
		"read released scalar": func(body []Statement) { body[3], body[4] = body[4], body[3] },
		"missing release":      func(body []Statement) { body[4] = ownedAssign("copy", checked) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := scalarPair(ownedDeclare("copy", checked), scalarDelete("alias"), scalarDelete("other"), ownedReturn(read))
			edit(bad.Functions[0].Body)
			if data, err := EmitCPP(bad); err == nil || len(data) != 0 {
				t.Fatal("invalid lifetime accepted")
			}
		})
	}
}

func TestCPPScalarRecordFields(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	for field, want := range scalarValueCases() {
		typ := RecordType([]RecordField{{Name: "field", Type: field}})
		for _, s := range []Statement{
			ownedDeclare("copy", ownedVar("src", typ)),
			ownedAssign("copy", ownedVar("src", typ)),
			ownedDeclare("projected", Expression{Op: "record-field", Name: "field", Type: field, Arguments: []Expression{ownedVar("src", typ)}}),
		} {
			// Moving the whole record is legal. Projecting its owner is a partial move.
			wholeMove := field == OwnedScalarType(TypeU32) && s.Value.Op == "variable"
			if got := flow.check(s, nil); (got == nil) != (want || wholeMove) {
				t.Errorf("field %s in %s: %v", field, s.Op, got)
			}
		}
	}
}
