package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestFreestandingAtomicTargetAssertions(t *testing.T) {
	scalar := kir.Expression{Op: "variable", Type: kir.TypeI32, Name: "counter"}
	value := kir.Expression{Op: "constant", Type: scalar.Type, Value: "0"}
	load := kir.Expression{Op: "atomic-load", Type: scalar.Type, Operator: "acquire", Arguments: []kir.Expression{scalar}}
	store := kir.Expression{Op: "atomic-store", Type: kir.TypeVoid, Operator: "release", Arguments: []kir.Expression{scalar, value}}
	trait := kir.Expression{Op: "atomic-always-lock-free", Type: kir.TypeBool, TypeArguments: []kir.Type{kir.TypeU64}}
	m := kir.Module{Version: kir.Version, Name: "atomics", Entry: "result", Functions: []kir.Function{{
		Name: "result", Symbol: "result", Result: scalar.Type, ExportC: true,
		Body: []kir.Statement{
			{Op: "declare", Name: scalar.Name, Type: scalar.Type, Value: &value},
			{Op: "discard", Value: &trait},
			{Op: "discard", Value: &store},
			{Op: "return", Value: &load},
		},
	}}}
	o := Options{Frontend: "frontend", Emit: "cpp", Freestanding: true}
	cpp, err := Emit(o, m)
	if err != nil {
		t.Fatal(err)
	}
	valueAssertion := "static_assert(std::atomic_ref<std::int32_t>::is_always_lock_free"
	if strings.Count(string(cpp), valueAssertion) != 1 || strings.Contains(string(cpp), "static_assert(std::atomic_ref<std::uint64_t>::is_always_lock_free") {
		t.Fatal("target assertions must cover each used storage type, independently of queried traits")
	}
	o.Freestanding = false
	cpp, err = Emit(o, m)
	if err != nil || strings.Contains(string(cpp), valueAssertion) {
		t.Fatalf("hosted emission acquired a target assertion: %v", err)
	}
}
