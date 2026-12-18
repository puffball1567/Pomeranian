package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDynamicCollectionsPreserveHostedBoundary(t *testing.T) {
	for _, element := range []kir.Type{kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64, kir.TypeF32, kir.TypeF64, kir.TypeString} {
		typ := kir.DynamicArrayType(element)
		for _, op := range []string{"dynamic-reversed", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes"} {
			e := kir.Expression{Op: op, Type: typ, Arguments: []kir.Expression{{Op: "dynamic-new", Type: typ}}}
			if op != "dynamic-reversed" && op != "dynamic-slice" {
				value := "0"
				kind := "constant"
				if element == kir.TypeBool {
					value = "false"
				}
				if element == kir.TypeString {
					kind = "string-literal"
					value = ""
				}
				e.Type = kir.TypeI64
				if op == "dynamic-includes" {
					e.Type = kir.TypeBool
				}
				e.Arguments = append(e.Arguments, kir.Expression{Op: kind, Type: element, Value: value})
			}
			result := e
			if e.Type == typ {
				result = kir.Expression{Op: "dynamic-len", Type: kir.TypeI64, Arguments: []kir.Expression{e}}
			}
			m := sampleModule()
			m.Memory = kir.MemoryHosted
			m.Functions[0].Result = result.Type
			m.Functions[0].Body[0].Value = &result
			ordinary := Options{Frontend: "unused", Emit: "cpp"}
			if _, err := Emit(ordinary, m); err != nil {
				t.Fatal("ordinary dynamic collection rejected", element, op, err)
			}
			strict := ordinary
			strict.Freestanding = true
			if out, err := Emit(strict, m); err == nil || len(out) != 0 {
				t.Fatal("dynamic collection bypassed hosted boundary", element, op, err)
			}
		}
	}
}
