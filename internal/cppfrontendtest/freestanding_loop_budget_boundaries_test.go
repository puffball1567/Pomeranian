package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const loopBudgetObserved = int64(-70001)

// Observe only the injected KIR guard's terminal action. Its condition,
// position, counter and all loop control remain unchanged. Normal-path tests
// execute the unmodified production fail-stop code separately. This observer
// neither installs signal handlers nor turns arbitrary native crashes into
// successful tests.
func observeLoopBudgetGuards(t *testing.T, module *kir.Module) int {
	t.Helper()
	count := 0
	var walk func([]kir.Statement)
	walk = func(body []kir.Statement) {
		for i := range body {
			s := &body[i]
			if s.Op == "if" && s.Condition != nil && s.Condition.Op == "binary" &&
				s.Condition.Operator == ">=" && len(s.Condition.Arguments) == 2 &&
				strings.HasPrefix(s.Condition.Arguments[0].Name, "__kir_loop_budget_") {
				if len(s.Then) != 1 || s.Then[0].Op != "trap" || len(s.Else) != 0 {
					t.Fatal("loop guard lost its explicit production fail-stop action")
				}
				value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "-70001"}
				s.Then = []kir.Statement{{Op: "return", Value: &value}}
				count++
			}
			walk(s.Body)
			walk(s.Then)
			walk(s.Else)
			for j := range s.Cases {
				walk(s.Cases[j].Body)
			}
		}
	}
	for i := range module.Functions {
		if module.Functions[i].Result != kir.TypeI64 {
			t.Fatal("guard observer requires int64 fixture functions")
		}
		walk(module.Functions[i].Body)
	}
	if count == 0 {
		t.Fatal("fixture did not contain an instrumented loop guard")
	}
	return count
}

func TestCPPFrontendFreestandingLoopBudgetBoundaries(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct {
		name, body string
		limit      uint64
		want       int64
	}{
		{"empty for", `for(let i=0;i<0;i++){}return 11;`, 1, 11},
		{"for exact", `let n=0;for(let i=0;i<6;i++){n++;}return n;`, 6, 6},
		{"for continue exact", `let n=0;for(let i=0;i<6;i++){n++;continue;}return n;`, 6, 6},
		{"for over", `let n=0;for(let i=0;i<6;i++){n++;}return n;`, 5, loopBudgetObserved},
		{"while exact", `let n=0;while(n<6){n++;}return n;`, 6, 6},
		{"while over", `let n=0;while(n<6){n++;}return n;`, 5, loopBudgetObserved},
		{"do exact", `let n=0;do{n++;}while(n<6);return n;`, 6, 6},
		{"do over", `let n=0;do{n++;}while(n<6);return n;`, 5, loopBudgetObserved},
		{"break at cap", `let n=0;for(;;){n++;if(n==6){break;}}return n;`, 6, 6},
		{"return at cap", `let n=0;for(;;){n++;if(n==6){return n;}}return 99;`, 6, 6},
		{"nested resets", `let n=0;for(let i=0;i<6;i++){for(let j=0;j<6;j++){n++;}}return n;`, 6, 36},
		{"nested over", `for(let i=0;i<2;i++){for(let j=0;j<6;j++){}}return 12;`, 5, loopBudgetObserved},
		{"break beyond cap", `let n=0;for(;;n++){if(n==6){break;}}return n;`, 6, loopBudgetObserved},
		{"final update", `let n=0;for(let i=0;i<6;n++,i++){continue;}return n;`, 6, 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := `function Evaluate(x:int64):int64{` + test.body + `}function result():int64{return Evaluate(0);}`
			data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: frontend, Emit: "kir", Freestanding: true, FreestandingMaxLoopIterations: test.limit,
			}, strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			module, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			observeLoopBudgetGuards(t, &module)
			code, err := kir.EmitCPP(module)
			if err != nil {
				t.Fatal(err)
			}
			checkFreestandingInputs(t, code, "source_fn_0", func(int64) int64 { return test.want }, []int64{0})
		})
	}
}

func TestCPPFrontendFreestandingLoopBudgetRejectsOldPlacement(t *testing.T) {
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingLoopBudgetSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	// Negative control: move the exit test into the body. Instrumentation
	// will then count the final condition-only pass as a seventh entry.
	changed := 0
	var moveCondition func([]kir.Statement)
	moveCondition = func(body []kir.Statement) {
		for i := range body {
			s := &body[i]
			if s.Op == "for" {
				stop := kir.Expression{Op: "unary", Type: kir.TypeBool, Operator: "!", Arguments: []kir.Expression{*s.Condition}}
				s.Condition = &kir.Expression{Op: "constant", Type: kir.TypeBool, Value: "true"}
				s.Body = append([]kir.Statement{{Op: "if", Condition: &stop, Then: []kir.Statement{{Op: "break"}}}}, s.Body...)
				changed++
			}
			moveCondition(s.Body)
		}
	}
	for i := range module.Functions {
		moveCondition(module.Functions[i].Body)
	}
	if changed != 1 {
		t.Fatalf("expected one native for, got %d", changed)
	}
	options.FreestandingMaxLoopIterations = 6
	data, err = sourcecompiler.Emit(options, module)
	if err != nil {
		t.Fatal(err)
	}
	module, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	observeLoopBudgetGuards(t, &module)
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingInputs(t, code, "source_fn_0", func(int64) int64 { return loopBudgetObserved }, []int64{5})
}
