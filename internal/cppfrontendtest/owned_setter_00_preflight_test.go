package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedSetterPreflight(t *testing.T) {
	options := sourcecompiler.Options{CPPBindings: nativeEnumCatalog(t)}
	sources := append([]string{ownedSetterSource(), ownedSetterScalarSource}, ownedSetterShapes()...)
	for i, s := range sources {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", options)
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendOwnedSetterContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedSetterSource()}, "main.kirsrc", sourcecompiler.Options{})
	var writes, reads int
	for _, f := range kir.InferOwnership(m).Functions {
		if strings.Contains(f.Name, "class_setter_OwnedCell_") {
			writes++
			if f.Result != kir.TypeVoid || f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("setter receiver contract", f.Name, f.Parameters[0].Ownership)
			}
		} else if strings.Contains(f.Name, "class_method_OwnedCell_") {
			reads++
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("readonly receiver contract", f.Name, f.Parameters[0].Ownership)
			}
		}
	}
	if writes != 24 || reads != 24 {
		t.Fatal("missing owned receiver contracts", writes, reads)
	}
}
