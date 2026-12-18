package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendTemporaryFieldMethodsPreflight(t *testing.T) {
	for i, source := range append([]string{temporaryFieldMethodsSource(), temporaryFieldScalarSource}, temporaryFieldMethodsShapes()...) {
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

func TestCPPFrontendTemporaryFieldMethodsContracts(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": temporaryFieldMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
	var calls, readReceivers, mutReceivers, readFields, mutFields, consumedFields, forwarded, selected int
	var visit func(any)
	visit = func(value any) {
		switch node := value.(type) {
		case map[string]any:
			if node["snapshotArguments"] == true {
				calls++
				f := functions[node["target"].(string)]
				if !f.Parameters[0].NoConsume {
					t.Fatal("lost NoConsume receiver", f.Name)
				}
				switch f.Parameters[0].Ownership {
				case kir.OwnershipBorrow:
					readReceivers++
				case kir.OwnershipBorrowMut:
					mutReceivers++
				default:
					t.Fatal("receiver became consuming")
				}
				for i, v := range node["arguments"].([]any)[1:] {
					a := v.(map[string]any)
					mode := f.Parameters[i+1].Ownership
					if a["op"] == "record-field" {
						root := a["arguments"].([]any)[0].(map[string]any)
						if root["op"] == "select" {
							selected++
						} else if root["op"] != "call" {
							t.Fatal("expected independent root", root["op"])
						}
						switch mode {
						case kir.OwnershipBorrow:
							readFields++
						case kir.OwnershipBorrowMut:
							mutFields++
						case kir.OwnershipConsume:
							consumedFields++
						default:
							t.Fatal("lost resource mode", f.Name)
						}
					} else if a["op"] == "variable" && mode == kir.OwnershipBorrow {
						forwarded++
					}
				}
			}
			for _, v := range node {
				visit(v)
			}
		case []any:
			for _, v := range node {
				visit(v)
			}
		}
	}
	visit(tree)
	if calls != 144 || readReceivers != 84 || mutReceivers != 60 || readFields != 60 || mutFields != 36 || consumedFields != 36 || forwarded != 12 || selected != 12 {
		t.Fatal("temporary field contracts", calls, readReceivers, mutReceivers, readFields, mutFields, consumedFields, forwarded, selected)
	}
}
