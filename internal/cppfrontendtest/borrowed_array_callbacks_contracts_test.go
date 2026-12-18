package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedArrayCallbacksContracts(t *testing.T) {
	seen := map[string]bool{}
	receivers := 0
	for _, source := range append([]string{borrowedArrayMatrixSource(), borrowedArrayOrderSource}, borrowedArrayPrograms()...) {
		m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{}))
		fs := map[string]kir.Function{}
		for _, f := range m.Functions {
			fs[f.Symbol] = f
		}
		var expression func(kir.Expression)
		expression = func(e kir.Expression) {
			if strings.HasPrefix(e.Op, "borrowed-array-") {
				seen[e.Op] = true
				base := 1
				switch e.Op {
				case "borrowed-array-reduce", "borrowed-array-reduceRight", "borrowed-array-findOr", "borrowed-array-findLastOr":
					base = 2
				}
				found := false
				for i, p := range fs[e.Target].Parameters {
					if p.NoConsume {
						found = true
						receivers++
						a := e.Arguments[base+i]
						if a.Op != "variable" || a.Type != p.Type {
							t.Fatal("unstable borrowed array receiver")
						}
						if p.Ownership != kir.OwnershipBorrow && p.Ownership != kir.OwnershipBorrowMut {
							t.Fatal("array callback consumed receiver")
						}
					}
				}
				if !found {
					t.Fatal("missing nonconsuming callback anchor")
				}
			}
			if e.Op == "function-ref" {
				if _, _, ok := kir.FunctionInfo(e.Type); !ok {
					t.Fatal("owner-bearing function-pointer ABI")
				}
			}
			for _, a := range e.Arguments {
				expression(a)
			}
		}
		var walk func([]kir.Statement)
		walk = func(body []kir.Statement) {
			for _, s := range body {
				if s.Value != nil {
					expression(*s.Value)
				}
				if s.Condition != nil {
					expression(*s.Condition)
				}
				walk(s.Body)
				walk(s.Else)
				for _, c := range s.Cases {
					walk(c.Body)
				}
			}
		}
		for _, f := range m.Functions {
			walk(f.Body)
		}
	}
	if len(seen) != 15 {
		t.Fatal("borrowed algorithm operation families", seen)
	}
	t.Logf("all 15 synchronous operation families; %d stable NoConsume receiver positions", receivers)
}
