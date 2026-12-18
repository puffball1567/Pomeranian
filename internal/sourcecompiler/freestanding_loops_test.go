package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFreestandingLoopBudgetKIR(t *testing.T) {
	zero := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	four := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "4"}
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	value := kir.Expression{Op: "variable", Type: kir.TypeI64, Name: "__kir_loop_budget_0"}
	condition := kir.Expression{Op: "binary", Type: kir.TypeBool, Operator: "<", Arguments: []kir.Expression{value, four}}
	increment := kir.Expression{Op: "binary", Type: kir.TypeI64, Operator: "+", Arguments: []kir.Expression{value, one}}
	module := sampleModule()
	module.Functions[0].Body = []kir.Statement{
		{Op: "declare", Name: "__kir_loop_budget_0", Type: kir.TypeI64, Value: &zero},
		{Op: "while", Condition: &condition, Body: []kir.Statement{{Op: "assign", Name: "__kir_loop_budget_0", Type: kir.TypeI64, Value: &increment}}},
		{Op: "return", Value: &value},
	}
	options := Options{Frontend: "unused", Emit: "kir", Freestanding: true, FreestandingMaxLoopIterations: 4}
	data, err := Emit(options, module)
	if err != nil {
		t.Fatal(err)
	}
	transformed, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	body := transformed.Functions[0].Body
	if len(body) != 4 || body[2].Op != "while" || body[1].Op != "declare" || body[1].Name == "__kir_loop_budget_0" ||
		len(body[2].Body) != 3 || body[2].Body[0].Op != "if" || body[2].Body[1].Op != "assign" || body[2].Body[2].Op != "assign" {
		t.Fatalf("unexpected bounded loop structure: %+v", body)
	}
	if len(module.Functions[0].Body) != 3 || len(module.Functions[0].Body[1].Body) != 1 {
		t.Fatal("instrumentation mutated input KIR")
	}
	options.Emit = "cpp"
	if _, err := Emit(options, module); err != nil {
		t.Fatalf("bounded C++ output: %v", err)
	}
	if err := (Options{Frontend: "unused", Emit: "cpp", FreestandingMaxLoopIterations: 1}).Validate(); err == nil {
		t.Fatal("loop budget accepted without freestanding profile")
	}
	if _, err := Emit(Options{Frontend: "unused", Emit: "cpp", Freestanding: true, FreestandingMaxLoopIterations: 1}, module); err != nil {
		t.Fatal(err)
	}
}
