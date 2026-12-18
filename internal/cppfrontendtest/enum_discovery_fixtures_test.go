package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

// Only selections and reviewed effect/retention promises enter the plan. Types,
// arity, enum identity, representation and passing modes must come from Clang.
func enumDiscoveryPlan(t *testing.T) (cppbindings.DiscoveryPlan, []kir.Function) {
	t.Helper()
	b, err := os.ReadFile(nativeEnumCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	var manual struct {
		Libraries []struct {
			Name      string
			Functions []struct {
				Name     string
				Contract kir.ForeignCPP
			}
		}
	}
	if err = json.Unmarshal(b, &manual); err != nil {
		t.Fatal(err)
	}
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "enums", Header: "native_enums.hpp"}
	var names []cppbindings.Selection
	for _, f := range manual.Libraries[0].Functions {
		s := cppbindings.DiscoverySelection{Name: f.Name, Symbol: f.Contract.Symbol, Effects: f.Contract.Effects, NoEscape: f.Contract.NoEscape, TrustReason: f.Contract.TrustReason}
		if f.Contract.ResultPassing == "enum-member" {
			s.Kind = "enum-member"
		}
		p.Functions = append(p.Functions, s)
		names = append(names, cppbindings.Selection{Name: f.Name})
	}
	c, err := cppbindings.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	functions, err := c.Resolve([]cppbindings.Import{{Library: p.Library, Names: names}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p, functions
}

func discoverEnumCatalog(t *testing.T) string {
	t.Helper()
	p, manual := enumDiscoveryPlan(t)
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cppbindings.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var names []cppbindings.Selection
	for _, s := range p.Functions {
		names = append(names, cppbindings.Selection{Name: s.Name})
	}
	functions, err := c.Resolve([]cppbindings.Import{{Library: p.Library, Names: names}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) != 46 || len(functions) != len(manual) {
		t.Fatal("incomplete discovered catalog", len(functions))
	}
	for i, f := range functions {
		want := manual[i]
		gotContract, wantContract := f.ForeignCPP, want.ForeignCPP
		if f.Name != want.Name || f.Result != want.Result || len(f.Parameters) != len(want.Parameters) || gotContract.Header != wantContract.Header || gotContract.Symbol != wantContract.Symbol || gotContract.ResultPassing != wantContract.ResultPassing || gotContract.NoEscape != wantContract.NoEscape || gotContract.Effects != wantContract.Effects || !gotContract.NoThrow {
			t.Fatal("discovery changed reviewed signature/contract", f.Name)
		}
		for j, v := range f.Parameters {
			wantMode := "value"
			if len(wantContract.ParameterPassing) > 0 {
				wantMode = wantContract.ParameterPassing[j]
			}
			if v.Type != want.Parameters[j].Type || gotContract.ParameterPassing[j] != wantMode {
				t.Fatal("discovery changed parameter", f.Name, j)
			}
		}
	}
	path := filepath.Join(t.TempDir(), "discovered-enums.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
