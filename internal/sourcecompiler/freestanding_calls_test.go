package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestFreestandingCallDepth(t *testing.T) {
	module := sampleModule()
	call := func(target string) *kir.Expression {
		return &kir.Expression{Op: "call", Type: kir.TypeI64, Target: target}
	}
	module.Functions[0].Body[0].Value = call("middle_symbol")
	module.Functions = append(module.Functions,
		kir.Function{Name: "middle", Symbol: "middle_symbol", Result: kir.TypeI64, Body: []kir.Statement{{Op: "return", Value: call("leaf_symbol")}}},
		kir.Function{Name: "leaf", Symbol: "leaf_symbol", Result: kir.TypeI64, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "7"}}}},
	)
	base := Options{Frontend: "unused", Emit: "cpp", Freestanding: true, FreestandingMaxCallDepth: 3}
	if _, err := Emit(base, module); err != nil {
		t.Fatalf("bounded direct call chain rejected: %v", err)
	}
	base.FreestandingMaxCallDepth = 2
	if _, err := Emit(base, module); err == nil || !strings.Contains(err.Error(), "source call depth 3") {
		t.Fatalf("over-depth call chain accepted: %v", err)
	}
	base.FreestandingMaxCallDepth = 3
	module.Functions[2].Body[0].Value = call("middle_symbol")
	if _, err := Emit(base, module); err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("mutual recursion accepted: %v", err)
	}
	if (Options{Frontend: "unused", Emit: "cpp", FreestandingMaxCallDepth: 3}).Validate() == nil {
		t.Fatal("call-depth option accepted without freestanding mode")
	}
}

func TestFreestandingCallDepthChecksNestedOperandsAndDeadFunctions(t *testing.T) {
	module := sampleModule()
	module.Functions = append(module.Functions,
		kir.Function{Name: "helper", Symbol: "helper_symbol", Result: kir.TypeI64, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}}}},
		kir.Function{Name: "unused", Symbol: "unused_symbol", Result: kir.TypeI64, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "call", Type: kir.TypeI64, Target: "helper_symbol"}}}},
	)
	module.Functions[0].Body[0].Value = &kir.Expression{Op: "binary", Type: kir.TypeI64, Operator: "+", Arguments: []kir.Expression{
		{Op: "constant", Type: kir.TypeI64, Value: "1"},
		{Op: "call", Type: kir.TypeI64, Target: "helper_symbol"},
	}}
	if err := validateFreestandingCallDepth(module, 1); err == nil {
		t.Fatal("nested or dead-function call was not counted")
	}
	if err := validateFreestandingCallDepth(module, 2); err != nil {
		t.Fatalf("two-level calls rejected: %v", err)
	}
	module.Functions[2].Body[0].Value = &kir.Expression{Op: "call", Type: kir.TypeI64, Target: "unused_symbol"}
	if err := validateFreestandingCallDepth(module, 3); err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("dead recursive function accepted: %v", err)
	}
	module.Functions[2].Body[0].Value = &kir.Expression{Op: "call", Type: kir.TypeI64, Target: "helper_symbol"}
	module.Functions[0].Body = []kir.Statement{{Op: "switch", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}, Cases: []kir.SwitchCase{{Values: []kir.Expression{{Op: "call", Type: kir.TypeI64, Target: "helper_symbol"}}}}}}
	if err := validateFreestandingCallDepth(module, 1); err == nil {
		t.Fatal("call in a runtime switch label was not counted")
	}
}

func TestFreestandingCallDepthForUpdate(t *testing.T) {
	m := sampleModule()
	helper := m.Functions[0]
	helper.Name, helper.Symbol, helper.ExportC = "helper", "helper_symbol", false
	m.Functions = append(m.Functions, helper)
	call := kir.Expression{Op: "call", Type: kir.TypeI64, Target: helper.Symbol}
	condition := kir.Expression{Op: "constant", Type: kir.TypeBool, Value: "true"}
	loop := kir.Statement{Op: "for", Condition: &condition, Post: []kir.Statement{{Op: "discard", Value: &call}}}
	m.Functions[0].Body = append([]kir.Statement{loop}, m.Functions[0].Body...)
	if err := validateFreestandingCallDepth(m, 1); err == nil {
		t.Fatal("call in a for update was not counted")
	}
	if err := validateFreestandingCallDepth(m, 2); err != nil {
		t.Fatal(err)
	}
}
