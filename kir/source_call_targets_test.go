package kir

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"strings"
	"testing"
)

func TestKoichiroCallsValidatesNestedWritesAndRemapsSnapshots(t *testing.T) {
	callback := FunctionType(nil, TypeI64)
	ref := func(target string) *Expression {
		return &Expression{Op: "function-ref", Type: callback, Target: target}
	}
	constant := func(value string) Expression { return Expression{Op: "constant", Type: TypeI64, Value: value} }
	m := Module{Version: Version, Name: "call_targets", Entry: "result", Memory: MemoryHosted, Functions: []Function{
		{Name: "First", Symbol: "first", Result: TypeI64, Body: []Statement{ownedReturn(constant("20"))}},
		{Name: "Second", Symbol: "second", Result: TypeI64, Body: []Statement{ownedReturn(constant("42"))}},
		{Name: "Other", Symbol: "other", Result: TypeI64, Body: []Statement{ownedReturn(constant("0"))}},
		{Name: "Result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{
			{Op: "declare", Name: "score", Type: callback, Value: ref("first"), KoichiroCalls: []string{"first", "second"}},
			{Op: "block", Body: []Statement{{Op: "assign", Name: "score", Type: callback, Value: ref("second")}}},
			ownedReturn(Expression{Op: "indirect-call", Type: TypeI64,
				Arguments: []Expression{{Op: "variable", Name: "score", Type: callback}}}),
		}},
	}}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := m.SourceKoichiroChecks()
	if err != nil || checks&koichirochecks.Locks == 0 || m.KoichiroCallsCount() != 1 ||
		strings.Count(string(code), "// @calls(kir_executable_0, kir_executable_1)") != 2 {
		t.Fatal("lost the declared callback set, its snapshot or the required checker axis")
	}
	m.Functions[3].Body[1].Body[0].Value = ref("other")
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "outside the declared @calls set") {
		t.Fatalf("accepted an undeclared target in a nested write: %v", err)
	}
}
