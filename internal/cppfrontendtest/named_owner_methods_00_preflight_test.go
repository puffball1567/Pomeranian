package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNamedOwnerMethodsPreflight(t *testing.T) {
	for i, source := range append([]string{namedOwnerMethodsSource(), namedOwnerMethodScalarSource}, namedOwnerMethodsShapes()...) {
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
				t.Fatal("unstable named owner method transport", err)
			}
			if _, err := kir.EmitCPP(n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendNamedOwnerMethodsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": namedOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
	var calls, readReceivers, mutableReceivers, borrowed, mutable, consumed int
	var visit func(any)
	visit = func(value any) {
		switch node := value.(type) {
		case map[string]any:
			if node["snapshotArguments"] == true {
				calls++
				fn := functions[node["target"].(string)]
				if !fn.Parameters[0].NoConsume {
					t.Fatal("receiver lost NoConsume", fn.Name)
				}
				switch fn.Parameters[0].Ownership {
				case kir.OwnershipBorrow:
					readReceivers++
				case kir.OwnershipBorrowMut:
					mutableReceivers++
				default:
					t.Fatal("receiver became consuming", fn.Name)
				}
				for i, value := range node["arguments"].([]any)[1:] {
					arg := value.(map[string]any)
					if arg["op"] != "variable" {
						continue
					}
					switch fn.Parameters[i+1].Ownership {
					case kir.OwnershipBorrow:
						borrowed++
					case kir.OwnershipBorrowMut:
						mutable++
					case kir.OwnershipConsume:
						consumed++
					}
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
	visit(tree)
	if calls != 120 || readReceivers != 60 || mutableReceivers != 60 || borrowed != 84 || mutable != 24 || consumed != 24 {
		t.Fatal("missing named-owner passing contracts", calls, readReceivers, mutableReceivers, borrowed, mutable, consumed)
	}
}
