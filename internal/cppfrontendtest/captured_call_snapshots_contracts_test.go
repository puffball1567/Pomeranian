package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendCapturedCallSnapshotsContracts(t *testing.T) {
	m := kir.InferOwnership(standardTextModule(t, map[string]string{"main.kirsrc": capturedCallSnapshotSource()}, "main.kirsrc", sourcecompiler.Options{}))
	fs := map[string]kir.Function{}
	for _, f := range m.Functions {
		fs[f.Symbol] = f
	}
	var calls, positions, reads, writes, staged, multi, shifted, indirect int
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "optional-call" || e.Op == "indirect-call" || e.Op == "function-ref" || e.Op == "discarded-owner-call" {
			indirect++
		}
		if e.Op == "call" {
			count, first := 0, -1
			for i, p := range fs[e.Target].Parameters {
				if p.NoConsume {
					if first < 0 {
						first = i
					}
					count++
					positions++
					if e.Arguments[i].Op != "variable" {
						t.Fatal("unstable receiver capture")
					}
					switch p.Ownership {
					case kir.OwnershipBorrow:
						reads++
					case kir.OwnershipBorrowMut:
						writes++
					default:
						t.Fatal("receiver consumed")
					}
				}
			}
			if count > 0 {
				calls++
			}
			if e.SnapshotArguments {
				staged++
				if count > 1 {
					multi++
				}
				if first > 0 {
					shifted++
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
		if strings.HasPrefix(f.Name, "Captured_") {
			walk(f.Body)
		}
	}
	if calls != 312 || positions != 324 || reads != 12 || writes != 312 || staged != 312 || multi != 12 || shifted != 60 || indirect != 0 {
		t.Fatal("captured snapshot contracts", calls, positions, reads, writes, staged, multi, shifted, indirect)
	}
}
