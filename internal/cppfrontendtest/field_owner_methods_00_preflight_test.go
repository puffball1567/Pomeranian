package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendFieldOwnerMethodsPreflight(t *testing.T) {
	for i, source := range append([]string{fieldOwnerMethodsSource(), fieldOwnerMethodScalarSource}, fieldOwnerMethodsShapes()...) {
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
				t.Fatal("unstable projected owner transport", err)
			}
			if _, err := kir.EmitCPP(n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendFieldOwnerMethodsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": fieldOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
	var calls, readReceivers, mutableReceivers, readFields, mutableFields, namedForwarding int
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
					mode := fn.Parameters[i+1].Ownership
					if arg["op"] == "record-field" {
						if mode == kir.OwnershipBorrow {
							readFields++
						} else if mode == kir.OwnershipBorrowMut {
							mutableFields++
						} else {
							t.Fatal("projected field must never be consumed", fn.Name)
						}
					} else if arg["op"] == "variable" && mode == kir.OwnershipBorrow {
						namedForwarding++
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
	if calls != 108 || readReceivers != 60 || mutableReceivers != 48 || readFields != 72 || mutableFields != 36 || namedForwarding != 12 {
		t.Fatal("missing field borrowing contracts", calls, readReceivers, mutableReceivers, readFields, mutableFields, namedForwarding)
	}
}
