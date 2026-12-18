package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOptionalOwnerMethodsContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": optionalOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{}))
	functions := map[string]kir.Function{}
	owners := map[kir.Type]bool{}
	for _, f := range m.Functions {
		functions[f.Symbol] = f
		if len(f.Parameters) > 0 && f.Parameters[0].NoConsume {
			owners[f.Parameters[0].Type] = true
		}
	}
	var calls, reads, writes, discards, ownedResults, fresh, mutableOwners, readonlyOwners, indirect int
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "optional-call" || e.Op == "indirect-call" || e.Op == "function-ref" || e.Op == "discarded-owner-call" {
			indirect++
		}
		if e.Op == "call" {
			f := functions[e.Target]
			if len(f.Parameters) > 0 && f.Parameters[0].NoConsume {
				calls++
				if e.Arguments[0].Op != "variable" {
					fresh++
				}
				switch f.Parameters[0].Ownership {
				case kir.OwnershipBorrow:
					reads++
				case kir.OwnershipBorrowMut:
					writes++
				default:
					t.Fatal("receiver became consuming", f.Name)
				}
			}
		}
		for _, a := range e.Arguments {
			expression(a)
		}
	}
	var statements func([]kir.Statement)
	statements = func(body []kir.Statement) {
		for _, s := range body {
			if s.Op == "declare" && owners[s.Type] {
				if s.ReadOnly {
					readonlyOwners++
				} else {
					mutableOwners++
				}
			}
			if s.Op == "discard" && s.Value != nil && s.Value.Op == "call" {
				discards++
				if strings.HasPrefix(string(s.Value.Type), "owned:") {
					ownedResults++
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
	for _, f := range m.Functions {
		if strings.HasPrefix(f.Name, "Optional_") {
			statements(f.Body)
		}
	}
	if calls != 456 || reads != 156 || writes != 300 || discards != 228 || ownedResults != 12 || fresh != 12 || mutableOwners != 60 || readonlyOwners != 12 || indirect != 0 {
		t.Fatal("optional owning call contracts", calls, reads, writes, discards, ownedResults, fresh, mutableOwners, readonlyOwners, indirect)
	}
}
