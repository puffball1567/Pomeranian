package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func ownedMethodInputs(t *testing.T) []string {
	t.Helper()
	example, err := os.ReadFile("../../examples/owned-methods.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]string{ownedMethodSource(), ownedMethodScalarSource}, ownedMethodShapes()...), string(example))
}

func TestCPPFrontendOwnedMethodPreflight(t *testing.T) {
	for i, s := range ownedMethodInputs(t) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendOwnedMethodContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedMethodSource()}, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable method contracts", err)
	}
	var reads, writes int
	for _, f := range m.Functions {
		if !strings.Contains(f.Name, "class_method_MethodCell_") {
			continue
		}
		p := f.Parameters[0]
		if !p.NoConsume {
			t.Fatal("missing nonconsumption contract", f.Name)
		}
		if p.Ownership == kir.OwnershipBorrow {
			reads++
		} else if p.Ownership == kir.OwnershipBorrowMut {
			writes++
		} else {
			t.Fatal("receiver can escape", f.Name, p.Ownership)
		}
	}
	if reads != 24 || writes != 36 {
		t.Fatal("missing read/write contracts", reads, writes)
	}
}
