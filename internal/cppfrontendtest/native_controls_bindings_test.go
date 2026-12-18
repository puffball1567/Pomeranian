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

func nativeControlCatalog(t *testing.T) string {
	t.Helper()
	base := nativeCounterCatalog(t)
	data, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string]any
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	var functions []any
	for _, name := range []string{"Live", "Created", "Released"} {
		functions = append(functions, map[string]any{"name": name, "parameters": []kir.Value{}, "result": kir.TypeI64, "contract": kir.ForeignCPP{Header: "native_control_stats.hpp", Symbol: "native_control::" + name, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Read-only lifecycle counters in the checked move-only counter fixture; no retained arguments."}})
	}
	catalog["libraries"] = append(catalog["libraries"].([]any), map[string]any{"name": "native_stats", "functions": functions})
	data, err = json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cppbindings.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal("invalid native control catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	// Check the added native header before any generated program is compiled.
	probe := filepath.Join(t.TempDir(), "stats.cpp")
	if err := os.WriteFile(probe, []byte("// @koichiro\n#include \"native_control_stats.hpp\"\n// @koichiro\n"), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, probe)
	return path
}
func nativeControlPrelude(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	catalog, err := cppbindings.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := catalog.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(t.TempDir(), "bindings.prelude")
	if err := os.WriteFile(result, data, 0600); err != nil {
		t.Fatal(err)
	}
	return result
}
