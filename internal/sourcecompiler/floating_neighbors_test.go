package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFloatingNeighborsPreserveFreestandingBoundary(t *testing.T) {
	for _, typ := range []kir.Type{kir.TypeF32, kir.TypeF64} {
		for _, op := range []string{"copy-sign", "next-after", "next-up", "next-down"} {
			e := kir.Expression{Op: "float-neighbor", Operator: op, Type: typ, Arguments: []kir.Expression{{Op: "constant", Type: typ, Value: "1.0"}}}
			if op == "copy-sign" || op == "next-after" {
				e.Arguments = append(e.Arguments, e.Arguments[0])
			}
			value := kir.Expression{Op: "float-classify", Operator: "finite", Type: kir.TypeBool, Arguments: []kir.Expression{e}}
			m := sampleModule()
			m.Functions[0].Result = kir.TypeBool
			m.Functions[0].Body[0].Value = &value
			ordinary := Options{Frontend: "unused", Emit: "cpp"}
			if _, err := Emit(ordinary, m); err != nil {
				t.Fatal("ordinary neighbor rejected", err)
			}
			ordinary.Freestanding = true
			if out, err := Emit(ordinary, m); err == nil || len(out) != 0 {
				t.Fatal("floating neighbor bypassed freestanding boundary")
			}
		}
	}
}
