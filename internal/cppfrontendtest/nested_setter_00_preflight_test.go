package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

// Resolve all positive source shapes before expensive native or compiler-memory
// builds. This checks frontend/KIR integration, including stage-specific errors.
func TestCPPFrontendNestedSetterPreflight(t *testing.T) {
	slots := uint32(1)
	options := sourcecompiler.Options{CPPBindings: nativeEnumCatalog(t), BoxSlots: &slots}
	sources := append([]string{nestedSetterSource(), nestedSetterScalarSource}, nestedSetterShapes()...)
	for i, s := range sources {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", options)
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
