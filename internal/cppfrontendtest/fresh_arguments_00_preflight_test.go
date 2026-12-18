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

func freshArgumentsOptions(t *testing.T) sourcecompiler.Options {
	t.Helper()
	slots := uint32(1)
	return sourcecompiler.Options{BoxSlots: &slots, CPPBindings: nativeControlCatalog(t)}
}
func freshArgumentsInputs(t *testing.T) []string {
	t.Helper()
	example, err := os.ReadFile("../../examples/fresh-arguments.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]string{freshArgumentsSource(), freshArgumentsScalarSource}, freshArgumentsShapes()...), string(example), freshArgumentsBoundedSource, freshArgumentsNativeSource)
}
func TestCPPFrontendFreshArgumentsPreflight(t *testing.T) {
	options := freshArgumentsOptions(t)
	for i, s := range freshArgumentsInputs(t) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", options)
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendFreshArgumentsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": freshArgumentsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("fresh argument transport", err)
	}
	modes := map[string]kir.OwnershipMode{"$Replace": kir.OwnershipConsume, "$Borrow": kir.OwnershipBorrow, "$Mutate": kir.OwnershipBorrowMut, "$Pass": kir.OwnershipConsume, "$WithDefault": kir.OwnershipConsume, "$Pair": kir.OwnershipBorrowMut}
	counts := map[kir.OwnershipMode]int{}
	for _, f := range m.Functions {
		if !strings.Contains(f.Name, "class_method_FreshCell_") || strings.Contains(f.Name, "$default_") {
			continue
		}
		for suffix, want := range modes {
			if !strings.HasSuffix(f.Name, suffix) {
				continue
			}
			if !f.Parameters[0].NoConsume || f.Parameters[1].Ownership != want {
				t.Fatal("fresh owner mode changed", f.Name, f.Parameters[1].Ownership, want)
			}
			counts[want]++
		}
	}
	if counts[kir.OwnershipBorrow] != 12 || counts[kir.OwnershipBorrowMut] != 24 || counts[kir.OwnershipConsume] != 36 {
		t.Fatal("missing fresh argument contracts", counts)
	}
}
