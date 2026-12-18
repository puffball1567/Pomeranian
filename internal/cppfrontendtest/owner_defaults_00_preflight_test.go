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

func ownerDefaultsInputs(t *testing.T) []string {
	t.Helper()
	example, err := os.ReadFile("../../examples/owner-defaults.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]string{ownerDefaultsSource(), ownerDefaultsScalarSource}, ownerDefaultsShapes()...), string(example))
}
func TestCPPFrontendOwnerDefaultsPreflight(t *testing.T) {
	for i, s := range ownerDefaultsInputs(t) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendOwnerDefaultsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownerDefaultsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("default adapter transport", err)
	}
	reads, writes := 0, 0
	for _, f := range m.Functions {
		if !strings.Contains(f.Name, "$default_") || !strings.Contains(f.Name, "DefaultCell_") {
			continue
		}
		p := f.Parameters[0]
		if !p.NoConsume {
			t.Fatal("adapter lost its receiver contract", f.Name)
		}
		switch p.Ownership {
		case kir.OwnershipBorrow:
			reads++
		case kir.OwnershipBorrowMut:
			writes++
		default:
			t.Fatal("adapter can consume receiver", f.Name, p.Ownership)
		}
	}
	if reads != 24 || writes != 36 {
		t.Fatal("missing default receiver contracts", reads, writes)
	}
}
