package kir

import (
	"strings"
	"testing"
)

func TestTaskStartMultipleArguments(t *testing.T) {
	atomic := SharedAtomicType(TypeI64)
	worker := callableRef("work", []Type{atomic, TypeU32}, TypeU32)
	start := func(arguments ...Expression) Expression {
		return Expression{Op: "task-start", Type: TaskType(TypeU32), Arguments: append([]Expression{worker}, arguments...)}
	}
	good := start(ownedVar("a", atomic), effectConstant(7))
	if err := validateTaskExpression(good); err != nil {
		t.Fatal(err)
	}
	for name, e := range map[string]Expression{
		"missing":  start(ownedVar("a", atomic)),
		"extra":    start(ownedVar("a", atomic), effectConstant(7), effectConstant(8)),
		"mismatch": start(effectConstant(7), ownedVar("a", atomic)),
	} {
		if err := validateTaskExpression(e); err == nil {
			t.Fatal("accepted", name)
		}
	}
	nine := make([]Type, maxTaskArguments+1)
	values := make([]Expression, len(nine))
	for i := range nine {
		nine[i], values[i] = TypeU32, effectConstant(1)
	}
	tooMany := Expression{Op: "task-start", Type: TaskType(TypeU32), Arguments: append([]Expression{callableRef("wide", nine, TypeU32)}, values...)}
	if err := validateTaskExpression(tooMany); err == nil || !strings.Contains(err.Error(), "one to 8") {
		t.Fatal("accepted more task arguments than the limit", err)
	}
	cpp := emitCPPTask(good, []string{"&work", "a", "7U"})
	for _, want := range []string{
		"kir_start_task<std::uint32_t, ", "auto kir_task_argument0 = a; auto kir_task_argument1 = 7U;",
		"(&work, std::move(kir_task_argument0), std::move(kir_task_argument1))",
	} {
		if !strings.Contains(cpp, want) {
			t.Fatalf("missing %q in %s", want, cpp)
		}
	}
	if !strings.Contains(cppTaskPrelude, "class... A") {
		t.Fatal("task prelude does not forward every argument")
	}
}
