// Package cppbindings resolves explicit native C++ interface contracts.
// Catalog decoding never infers safety. Optional Clang discovery extracts
// supported signatures under explicit reviewed contracts; linking is separate.
package cppbindings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"io"
)

const MaxBytes = 1024 * 1024
const MaxFunctions = 256

type definition struct {
	Name       string          `json:"name"`
	Parameters []kir.Value     `json:"parameters"`
	Result     kir.Type        `json:"result"`
	Contract   *kir.ForeignCPP `json:"contract"`
}
type library struct {
	Name      string       `json:"name"`
	Functions []definition `json:"functions"`
}
type document struct {
	Version   int       `json:"version"`
	Libraries []library `json:"libraries"`
}

// Catalog is immutable after Decode. Resolution returns independent copies.
type Catalog struct {
	libraries map[string]map[string]kir.Function
	enumTypes map[string]map[string]enumBinding
	// types and adapters hold C imports. Adapter keys are logical headers.
	types    map[string]map[string]kir.Type
	adapters map[string]cAdapter
}

func Decode(input io.Reader) (*Catalog, error) {
	data, err := io.ReadAll(io.LimitReader(input, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("C++ bindings exceed 1 MiB")
	}
	if err = uniqueJSONKeys(data); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var doc document
	if err = decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("C++ bindings: %w", err)
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("C++ bindings require exactly one JSON document")
	}
	if doc.Version != 1 || len(doc.Libraries) == 0 || len(doc.Libraries) > MaxFunctions {
		return nil, fmt.Errorf("C++ bindings require version 1 and 1..256 libraries")
	}
	catalog := &Catalog{libraries: make(map[string]map[string]kir.Function)}
	var functions []kir.Function
	for _, lib := range doc.Libraries {
		if !libraryName(lib.Name) || len(lib.Functions) == 0 {
			return nil, fmt.Errorf("invalid or empty C++ library %q", lib.Name)
		}
		if _, ok := catalog.libraries[lib.Name]; ok {
			return nil, fmt.Errorf("duplicate C++ library %q", lib.Name)
		}
		entries := make(map[string]kir.Function)
		catalog.libraries[lib.Name] = entries
		for _, def := range lib.Functions {
			if !sourceName(def.Name) || def.Contract == nil {
				return nil, fmt.Errorf("C++ binding %q requires a valid name and explicit contract", def.Name)
			}
			if _, ok := entries[def.Name]; ok {
				return nil, fmt.Errorf("duplicate C++ binding %s/%s", lib.Name, def.Name)
			}
			if len(functions) == MaxFunctions {
				return nil, fmt.Errorf("C++ bindings exceed 256 functions")
			}
			if len(def.Parameters) > 64 {
				return nil, fmt.Errorf("C++ binding exceeds 64 parameters")
			}
			for _, p := range def.Parameters {
				if !sourceName(p.Name) {
					return nil, fmt.Errorf("invalid C++ parameter name %q", p.Name)
				}
			}
			f := kir.Function{Name: def.Name, Symbol: fmt.Sprintf("cpp_binding_%d", len(functions)), Parameters: def.Parameters, Result: def.Result, ForeignCPP: def.Contract}
			entries[def.Name] = f
			functions = append(functions, f)
		}
	}
	if err = validateFunctions(functions); err != nil {
		return nil, fmt.Errorf("C++ bindings: %w", err)
	}
	return catalog, nil
}

// Reuse the backend's exact ABI/type/ownership rules without compiling or
// trusting declarations merely because a manifest was well-formed JSON.
func validateFunctions(functions []kir.Function) error {
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	probe := kir.Function{Name: "BindingProbe", Symbol: "cpp_binding_probe", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &value}}}
	all := append(append([]kir.Function(nil), functions...), probe)
	// KIR display names need not be globally unique across import namespaces.
	for i := range functions {
		all[i].Name = all[i].Symbol
	}
	return kir.Validate(kir.Module{Version: kir.Version, Name: "cpp_bindings", Memory: kir.MemoryHosted, Entry: probe.Symbol, Functions: all})
}
