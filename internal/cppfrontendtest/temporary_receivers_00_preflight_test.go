package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTemporaryReceiversPreflight(t *testing.T) {
	for i, source := range append([]string{temporaryReceiversSource()}, temporaryReceiversShapes()...) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			n, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(n)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable retained-receiver transport", err)
			}
			if _, err := kir.EmitCPP(n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendTemporaryReceiversContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": temporaryReceiversSource()}, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Symbol] = f
	}
	var tree any
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	var fresh, named, adapterNamed int
	var inDefaultAdapter bool
	var visit func(any)
	visit = func(value any) {
		switch node := value.(type) {
		case map[string]any:
			if node["snapshotArguments"] == true {
				args := node["arguments"].([]any)
				receiver := args[0].(map[string]any)
				if receiver["op"] == "variable" {
					named++
					if inDefaultAdapter {
						adapterNamed++
					}
				} else {
					fresh++
				}
				fn := functions[node["target"].(string)]
				if len(fn.Parameters) == 0 || !fn.Parameters[0].NoConsume || (fn.Parameters[0].Ownership != kir.OwnershipBorrow && fn.Parameters[0].Ownership != kir.OwnershipBorrowMut) {
					t.Fatal("receiver lost its nonconsuming borrow contract", fn.Name)
				}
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
	for _, value := range tree.(map[string]any)["functions"].([]any) {
		fn := value.(map[string]any)
		inDefaultAdapter = strings.Contains(fn["name"].(string), "$default_")
		visit(fn)
	}
	// Each payload has one named source.Change call and one named forwarding
	// call inside its synthesized default adapter, in addition to fresh calls.
	if fresh != 108 || named != 24 || adapterNamed != 12 {
		t.Fatal("missing fresh, stable or adapter receiver contracts", fresh, named, adapterNamed)
	}
}
