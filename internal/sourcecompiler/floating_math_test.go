package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFloatingMathPreservesFreestandingBoundary(t *testing.T) {
	for _, typ := range []kir.Type{kir.TypeF32, kir.TypeF64} {
		for _, op := range []string{"abs", "floor", "ceil", "trunc", "round", "min", "max"} {
			e := kir.Expression{Op: "float-math", Operator: op, Type: typ, Arguments: []kir.Expression{{Op: "constant", Type: typ, Value: "1.25"}}}
			if op == "min" || op == "max" {
				e.Op = "minmax"
			}
			m := sampleModule()
			m.Functions[0].Result = typ
			m.Functions[0].Body[0].Value = &e
			ordinary := Options{Frontend: "unused", Emit: "cpp"}
			if _, err := Emit(ordinary, m); err != nil {
				t.Fatal("ordinary math rejected", op, err)
			}
			strict := ordinary
			strict.Freestanding = true
			if out, err := Emit(strict, m); err == nil || len(out) != 0 {
				t.Fatal("floating math bypassed freestanding profile", op, err)
			}
		}
	}
}
