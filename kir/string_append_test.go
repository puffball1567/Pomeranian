package kir

import (
	"bytes"
	"strings"
	"testing"
)

func appendStringStatement(suffix Expression) Statement {
	e := Expression{Op: "string-concat", Type: TypeString, Arguments: []Expression{{Op: "variable", Type: TypeString, Name: "text"}, suffix}}
	return Statement{Op: "assign", Name: "text", Type: TypeString, Value: &e}
}

func TestCPPStringAppendAssignments(t *testing.T) {
	other := Expression{Op: "variable", Type: TypeString, Name: "suffix"}
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "6100ff"}
	window := Expression{Op: "string-slice", Type: TypeString, Arguments: []Expression{other, {Op: "constant", Type: TypeI64, Value: "0"}, {Op: "constant", Type: TypeI64, Value: "1"}}}
	for _, suffix := range []Expression{other, {Op: "variable", Type: TypeString, Name: "text"}, literal, window, {Op: "string-concat", Type: TypeString, Arguments: []Expression{other, literal}}} {
		s := appendStringStatement(suffix)
		if !cppStringAppendAssignment(s, Function{}) {
			t.Fatal("independent suffix not optimized", suffix.Op)
		}
		names := map[string]string{"text": "l0", "suffix": "l1"}
		index := 0
		code, err := emitCPPStatements(Function{}, []Statement{s}, names, map[string]Type{"text": TypeString, "suffix": TypeString}, nil, &index, 1, nil, cppContractProof{})
		if err != nil || !strings.Contains(code, "l0.append(") || strings.Contains(code, "l0 = ") {
			t.Fatal("append lowering missing", err, code)
		}
		if names["text"] != "l0" || index != 0 {
			t.Fatal("append modified surrounding bindings")
		}
	}
	for _, suffix := range []Expression{{Op: "string-slice", Type: TypeString, Arguments: []Expression{{Op: "variable", Type: TypeString, Name: "text"}, {Op: "constant", Type: TypeI64, Value: "0"}, {Op: "constant", Type: TypeI64, Value: "1"}}}, {Op: "call", Type: TypeString, Target: "effect"}, {Op: "intrinsic", Type: TypeString}, {Op: "future-operation", Type: TypeString}} {
		if cppStringAppendAssignment(appendStringStatement(suffix), Function{}) {
			t.Fatal("unsafe suffix optimized", suffix.Op)
		}
	}
	for _, mode := range []OwnershipMode{OwnershipAuto, OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		if cppStringAppendAssignment(appendStringStatement(other), Function{Parameters: []Value{{Name: "text", Type: TypeString, Ownership: mode}}}) {
			t.Fatal("non-value parameter optimized", mode)
		}
	}
	if !cppStringAppendAssignment(appendStringStatement(other), Function{Parameters: []Value{{Name: "text", Type: TypeString, Ownership: OwnershipValue}}}) {
		t.Fatal("owned parameter not optimized")
	}
	for _, s := range []Statement{{Op: "declare", Name: "text"}, {Op: "assign", Name: "other", Value: appendStringStatement(other).Value}, {Op: "assign", Name: "text"}} {
		if cppStringAppendAssignment(s, Function{}) {
			t.Fatal("unrelated statement optimized")
		}
	}
}

func TestCPPStringAppendTransport(t *testing.T) {
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions = append(m.Functions, Function{Name: "Append", Symbol: "append_text", Parameters: []Value{{Name: "text", Type: TypeString}, {Name: "suffix", Type: TypeString}}, Result: TypeString, Body: []Statement{appendStringStatement(Expression{Op: "variable", Type: TypeString, Name: "suffix"}), ownedReturn(Expression{Op: "variable", Type: TypeString, Name: "text"})}})
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(cpp), "p0.append(p1);") {
		t.Fatal("owned value append not emitted", err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("append optimization mutated transported KIR", err)
	}
}
