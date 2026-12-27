package kir

import (
	"strings"
	"testing"
)

func TestAtomicObjectLockFreedom(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		for _, shared := range []bool{false, true} {
			storage := Expression{Op: "variable", Type: typ, Name: "obj"}
			result := TypeBool
			if shared {
				storage.Type = SharedAtomicType(typ)
				result = RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeBool}})
			}
			e := Expression{Op: "atomic-is-lock-free", Type: result, Arguments: []Expression{storage}}
			if err := validateAtomicOperation(e); err != nil {
				t.Fatalf("%s: %v", storage.Type, err)
			}
			code := emitCPPAtomic(e, []string{"obj"})
			if strings.Contains(code, "memory_order") || !strings.Contains(code, "kir_atomic_is_lock_free(") {
				t.Fatalf("unexpected query %s", code)
			}
			if shared && !strings.Contains(code, "if (!obj) return {};") {
				t.Fatalf("unguarded Atomic handle: %s", code)
			}
			for _, mutate := range []func(*Expression){
				func(x *Expression) { x.Operator = "relaxed" },
				func(x *Expression) { x.TypeArguments = []Type{typ} },
				func(x *Expression) { x.Arguments = nil },
				func(x *Expression) { x.Arguments = []Expression{storage, storage} },
				func(x *Expression) { x.Arguments = []Expression{{Op: "constant", Type: typ}} },
				func(x *Expression) { x.Type = TypeI32 },
			} {
				bad := e
				mutate(&bad)
				if err := validateAtomicOperation(bad); err == nil {
					t.Fatalf("accepted malformed query: %+v", bad)
				}
			}
		}
	}
}

// The C++-shaped query on an Atomic handle returns bool and traps on an
// empty handle instead of reporting absence.
func TestAtomicHandleLockFreedomBoolean(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeU16, TypeI32, TypeU64} {
		storage := Expression{Op: "variable", Type: SharedAtomicType(typ), Name: "obj"}
		e := Expression{Op: "atomic-is-lock-free", Type: TypeBool, Arguments: []Expression{storage}}
		if err := validateAtomicOperation(e); err != nil {
			t.Fatalf("%s: %v", storage.Type, err)
		}
		code := emitCPPAtomic(e, []string{"obj"})
		if !strings.Contains(code, "if (!obj) kir_trap(); return kir_atomic_is_lock_free(*obj);") || strings.Contains(code, "return {}") {
			t.Fatalf("unexpected handle query %s", code)
		}
	}
}
