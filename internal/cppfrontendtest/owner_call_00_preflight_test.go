package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func ownerCallInputs(t *testing.T) []string {
	t.Helper()
	example, err := os.ReadFile("../../examples/owner-call-snapshots.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]string{ownerCallSource(), ownerCallScalarSource}, ownerCallShapes()...), string(example))
}

func TestCPPFrontendOwnerCallContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownerCallSource()}, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("snapshot call transport", err)
	}
	var tree any
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	count := 0
	var visit func(any)
	visit = func(value any) {
		switch node := value.(type) {
		case map[string]any:
			if node["snapshotArguments"] == true {
				count++
			}
			for _, child := range node {
				visit(child)
			}
		case []any:
			for _, child := range node {
				visit(child)
			}
		}
	}
	visit(tree)
	if count != 84 {
		t.Fatal("missing checked snapshot calls", count)
	}
}
func TestCPPFrontendOwnerCallPreflight(t *testing.T) {
	for i, s := range ownerCallInputs(t) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			if _, err := kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
