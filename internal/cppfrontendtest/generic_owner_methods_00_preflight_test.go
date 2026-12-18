package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendGenericOwnerMethodsPreflight(t *testing.T) {
	for i, source := range append([]string{genericOwnerMethodsSource(), genericOwnerMethodScalarSource}, genericOwnerMethodsShapes()...) {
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
				t.Fatal("unstable generic owner method transport", err)
			}
			if _, err := kir.EmitCPP(n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendGenericOwnerMethodsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": genericOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
	var named, fresh, read, mutable, twoTypes int
	var visit func(any)
	visit = func(value any) {
		switch node := value.(type) {
		case map[string]any:
			if node["snapshotArguments"] == true {
				args := node["arguments"].([]any)
				if args[0].(map[string]any)["op"] == "variable" {
					named++
				} else {
					fresh++
				}
				fn := functions[node["target"].(string)]
				if len(fn.TypeParameters) == 0 || !fn.Parameters[0].NoConsume {
					t.Fatal("snapshot lost its generic retained receiver", fn.Name)
				}
				if fn.Parameters[0].Ownership == kir.OwnershipBorrow {
					read++
				} else if fn.Parameters[0].Ownership == kir.OwnershipBorrowMut {
					mutable++
				} else {
					t.Fatal("receiver became consuming", fn.Name)
				}
				if len(node["typeArguments"].([]any)) == 2 {
					twoTypes++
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
	if named != 108 || fresh != 24 || read != 60 || mutable != 72 || twoTypes != 12 {
		t.Fatal("missing generic call contracts", named, fresh, read, mutable, twoTypes)
	}
}
