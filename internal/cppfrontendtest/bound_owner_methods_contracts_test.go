package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBoundOwnerMethodsContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": boundOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{}))
	functions := map[string]kir.Function{}
	owners := map[kir.Type]bool{}
	for _, f := range m.Functions {
		functions[f.Symbol] = f
		if len(f.Parameters) > 0 && f.Parameters[0].NoConsume {
			owners[f.Parameters[0].Type] = true
		}
	}
	var mutable, readonly, calls, reads, writes, indirect int
	histogram := map[int]int{}
	for _, f := range m.Functions {
		if !strings.HasPrefix(f.Name, "Bound_") {
			continue
		}
		bindings := map[string]bool{}
		uses := map[string]int{}
		var statements func([]kir.Statement)
		var expression func(kir.Expression)
		expression = func(e kir.Expression) {
			if e.Op == "function-ref" || e.Op == "indirect-call" || e.Op == "bound-capture" {
				indirect++
			}
			if e.Op == "call" {
				target := functions[e.Target]
				if len(target.Parameters) > 0 && target.Parameters[0].NoConsume {
					if len(e.Arguments) == 0 || e.Arguments[0].Op != "variable" {
						t.Fatal("bound receiver must retain a name")
					}
					name := e.Arguments[0].Name
					if _, ok := bindings[name]; !ok || bindings[name] {
						t.Fatal("bound receiver must own mutable local storage", name)
					}
					calls++
					uses[name]++
					switch target.Parameters[0].Ownership {
					case kir.OwnershipBorrow:
						reads++
					case kir.OwnershipBorrowMut:
						writes++
					default:
						t.Fatal("receiver became consuming", target.Name)
					}
				}
			}
			for _, a := range e.Arguments {
				expression(a)
			}
		}
		statements = func(body []kir.Statement) {
			for _, s := range body {
				if s.Op == "declare" && owners[s.Type] {
					bindings[s.Name] = s.ReadOnly
					if s.ReadOnly {
						readonly++
					} else {
						mutable++
					}
				}
				if s.Value != nil {
					expression(*s.Value)
				}
				if s.Condition != nil {
					expression(*s.Condition)
				}
				statements(s.Body)
				statements(s.Then)
				statements(s.Else)
				for _, c := range s.Cases {
					statements(c.Body)
				}
			}
		}
		statements(f.Body)
		for name, count := range uses {
			if bindings[name] {
				t.Fatal("borrowed a readonly capture", name)
			}
			histogram[count]++
		}
	}
	if mutable != 120 || readonly != 12 || calls != 228 || reads != 24 || writes != 204 || indirect != 0 || histogram[1] != 36 || histogram[2] != 60 || histogram[3] != 24 {
		t.Fatal("bound receiver storage/contracts", mutable, readonly, calls, reads, writes, indirect, histogram)
	}
}
