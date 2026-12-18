package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedInferenceContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": borrowedInferenceSource()}, "main.kirsrc", sourcecompiler.Options{}))
	fs := map[string]kir.Function{}
	for _, f := range m.Functions {
		fs[f.Symbol] = f
	}
	seen := map[string]bool{}
	calls, positions, indexed, defaults, prefixes := 0, 0, 0, 0, 0
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if strings.HasPrefix(e.Op, "borrowed-array-") {
			calls++
			seen[e.Op] = true
			f := fs[e.Target]
			if len(e.TypeArguments) != len(f.TypeParameters) || len(e.TypeArguments) == 0 {
				t.Fatal("missing inferred specialization", f.Name)
			}
			for _, typ := range e.TypeArguments {
				if strings.Contains(string(typ), "parameter:") {
					t.Fatal("unresolved caller parameter", f.Name, typ)
				}
			}
			base := 1
			if e.Op == "borrowed-array-reduce" || e.Op == "borrowed-array-reduceRight" || e.Op == "borrowed-array-findOr" || e.Op == "borrowed-array-findLastOr" {
				base = 2
			}
			for i, p := range f.Parameters {
				if p.NoConsume {
					positions++
					if p.Ownership != kir.OwnershipBorrowMut || e.Arguments[base+i].Op != "variable" {
						t.Fatal("receiver contract lost")
					}
				}
			}
			if strings.Contains(f.Name, "Indexed") {
				indexed++
				if e.TypeArguments[len(e.TypeArguments)-1] != kir.TypeI64 {
					t.Fatal("index was not inferred as int64")
				}
			}
			if strings.Contains(f.Name, "Default") {
				defaults++
				_, element, _ := kir.ArrayInfo(e.Arguments[0].Type)
				if element == "" {
					element, _ = kir.DynamicArrayInfo(e.Arguments[0].Type)
				}
				if e.TypeArguments[0] != element {
					t.Fatal("default shadowed element evidence", e.TypeArguments[0], element)
				}
			}
			if strings.Contains(f.Name, "Prefix") {
				prefixes++
				if len(e.TypeArguments) != 2 || e.TypeArguments[0] != kir.TypeI8 {
					t.Fatal("explicit prefix lost")
				}
			}
		}
		if e.Op == "function-ref" {
			for _, p := range fs[e.Target].Parameters {
				if p.NoConsume {
					t.Fatal("owner-bearing callable ABI escaped")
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
	if len(seen) != 17 || calls != 396 || positions != 396 || indexed != 12 || defaults != 24 || prefixes != 12 {
		t.Fatal("inferred callback contracts", len(seen), calls, positions, indexed, defaults, prefixes)
	}
	t.Logf("17 operation families; 396 inferred generic targets / mutable NoConsume receiver positions; 12 inferred int64 index types, 24 inferred/defaulted bindings and 12 explicit type prefixes")
}
