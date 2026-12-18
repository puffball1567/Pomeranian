package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedSortContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": borrowedSortSource()}, "main.kirsrc", sourcecompiler.Options{}))
	fs := map[string]kir.Function{}
	for _, f := range m.Functions {
		fs[f.Symbol] = f
	}
	calls, receivers, keys := 0, 0, 0
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "borrowed-array-toSorted" || e.Op == "borrowed-array-toSortedBy" {
			calls++
			f, ok := fs[e.Target]
			if !ok {
				t.Fatal("lost direct sort target")
			}
			captures := len(e.Arguments) - 1
			if e.Op == "borrowed-array-toSortedBy" {
				keys++
				if len(f.Parameters) != captures+2 {
					t.Fatal("indexed key signature lost")
				}
			}
			for i, p := range f.Parameters {
				if !p.NoConsume {
					continue
				}
				receivers++
				if i >= captures || e.Arguments[i+1].Op != "variable" || e.Arguments[i+1].Type != p.Type || p.Ownership != kir.OwnershipBorrowMut {
					t.Fatal("sort receiver contract lost")
				}
			}
			if !strings.Contains(string(e.Arguments[0].Type), "record:") {
				t.Fatal("typed payload records lost")
			}
		}
		if e.Op == "function-ref" {
			for _, p := range fs[e.Target].Parameters {
				if p.NoConsume {
					t.Fatal("borrowed target escaped as function pointer")
				}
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
	if calls != 48 || receivers != 48 || keys != 24 {
		t.Fatal("borrowed sort contracts", calls, receivers, keys)
	}
	t.Logf("48 direct sort operations / 48 mutable NoConsume receivers / 24 indexed cached-key operations")
}
