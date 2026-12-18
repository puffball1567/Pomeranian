package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func ownerArgumentCatalog(t *testing.T) string {
	t.Helper()
	base := nativeControlCatalog(t)
	data, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string]any
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	var functions []any
	for _, f := range []struct {
		name   string
		params []kir.Value
		result kir.Type
	}{
		{"Reset", nil, kir.TypeVoid}, {"Step", []kir.Value{{Name: "tag", Type: kir.TypeI64}, {Name: "value", Type: kir.TypeI64}}, kir.TypeI64}, {"Count", nil, kir.TypeI64}, {"At", []kir.Value{{Name: "index", Type: kir.TypeI64}}, kir.TypeI64}, {"Moves", nil, kir.TypeI64},
	} {
		functions = append(functions, map[string]any{"name": f.name, "parameters": f.params, "result": f.result, "contract": kir.ForeignCPP{Header: "owner_argument_trace.hpp", Symbol: "owner_argument_trace::" + f.name, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Bounded scalar trace and native move counters for deterministic argument-order verification; no borrowed parameters."}})
	}
	catalog["libraries"] = append(catalog["libraries"].([]any), map[string]any{"name": "argument_trace", "functions": functions})
	data, err = json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cppbindings.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	probe := filepath.Join(t.TempDir(), "trace.cpp")
	if err := os.WriteFile(probe, []byte("// @koichiro\n#include \"owner_argument_trace.hpp\"\n// @koichiro\n"), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, probe)
	return path
}
