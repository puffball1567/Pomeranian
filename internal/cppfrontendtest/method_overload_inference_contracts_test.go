package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMethodOverloadInferenceContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": methodOverloadInferenceSource()}, "main.kirsrc", sourcecompiler.Options{}))
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Symbol] = f
	}
	families := map[string]bool{}
	calls := 0
	var expr func(kir.Expression)
	expr = func(e kir.Expression) {
		if strings.HasPrefix(e.Op, "borrowed-array-") {
			calls++
			families[e.Op] = true
			f, ok := functions[e.Target]
			if !ok || len(e.TypeArguments) == 0 || len(e.TypeArguments) != len(f.TypeParameters) {
				t.Fatal("incomplete overload specialization")
			}
			for _, typ := range e.TypeArguments {
				if strings.Contains(string(typ), "parameter") {
					t.Fatal("unresolved overload type", typ)
				}
			}
			base := 1
			if e.Op == "borrowed-array-reduce" || e.Op == "borrowed-array-reduceRight" || e.Op == "borrowed-array-findOr" || e.Op == "borrowed-array-findLastOr" {
				base = 2
			}
			if len(f.Parameters) == 0 || !f.Parameters[0].NoConsume || f.Parameters[0].Ownership != kir.OwnershipBorrowMut || e.Arguments[base].Op != "variable" {
				t.Fatal("selected overload lost original receiver borrow")
			}
		}
		if e.Op == "function-ref" {
			for _, p := range functions[e.Target].Parameters {
				if p.NoConsume {
					t.Fatal("owning overload escaped as function reference")
				}
			}
		}
		for _, a := range e.Arguments {
			expr(a)
		}
	}
	var body func([]kir.Statement)
	body = func(ss []kir.Statement) {
		for _, s := range ss {
			if s.Value != nil {
				expr(*s.Value)
			}
			if s.Condition != nil {
				expr(*s.Condition)
			}
			body(s.Body)
			body(s.Else)
			for _, c := range s.Cases {
				body(c.Body)
			}
		}
	}
	for _, f := range m.Functions {
		body(f.Body)
	}
	if calls != 396 || len(families) != 17 {
		t.Fatal("overload operation inventory", calls, len(families))
	}
	t.Log("396 selected closed generic targets; 17 borrowed algorithm families; original mutable NoConsume receiver storage")
}
