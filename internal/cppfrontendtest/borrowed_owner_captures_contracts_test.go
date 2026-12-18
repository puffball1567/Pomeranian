package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedOwnerCapturesContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": borrowedOwnerCaptureSource()}, "main.kirsrc", sourcecompiler.Options{}))
	functions := map[string]kir.Function{}
	var captures, reads, writes int
	for _, f := range m.Functions {
		functions[f.Symbol] = f
		if !strings.Contains(f.Name, "$arrow_") {
			continue
		}
		for _, p := range f.Parameters {
			if !p.NoConsume {
				continue
			}
			captures++
			switch p.Ownership {
			case kir.OwnershipBorrow:
				reads++
			case kir.OwnershipBorrowMut:
				writes++
			default:
				t.Fatal("capture became consuming", f.Name)
			}
		}
	}
	var calls, readonly, mutable, indirect int
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "optional-call" || e.Op == "indirect-call" || e.Op == "function-ref" || e.Op == "discarded-owner-call" {
			indirect++
		}
		if e.Op == "call" {
			for i, p := range functions[e.Target].Parameters {
				if p.NoConsume {
					calls++
					if e.Arguments[i].Op != "variable" {
						t.Fatal("capture storage was not retained")
					}
					if p.Ownership == kir.OwnershipBorrow {
						readonly++
					} else if p.Ownership == kir.OwnershipBorrowMut {
						mutable++
					} else {
						t.Fatal("consuming receiver")
					}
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
			walk(s.Then)
			walk(s.Else)
		}
	}
	for _, f := range m.Functions {
		if strings.HasPrefix(f.Name, "Capture_") {
			walk(f.Body)
		}
	}
	if captures != 96 || reads != 12 || writes != 84 || calls != 180 || readonly != 12 || mutable != 168 || indirect != 0 {
		t.Fatal("borrowed capture contracts", captures, reads, writes, calls, readonly, mutable, indirect)
	}
}
