package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilteredGlobalDiscovery(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	d := t.TempDir()
	header := `#include <cstdint>
#include <memory>
using Number=std::uint64_t;
inline Number global_value(Number x) noexcept{return x;}
inline Number cxx_throwing(Number x){return x;}
extern "C" {inline Number c_value(Number x){return x;}}
`
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"global_value", "c_value", "cxx_throwing"} {
		p := DiscoveryPlan{Version: 1, Library: "globals", Header: "api.hpp", Functions: []DiscoverySelection{{Name: "Value", Symbol: symbol, TrustReason: "Reviewed synchronous scalar fixture."}}}
		b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
		if symbol == "cxx_throwing" {
			if err == nil || len(b) != 0 || !strings.Contains(err.Error(), "nonthrowing exception specification") {
				t.Fatalf("potentially throwing C++ declaration emitted bindings: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		c, err := Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		f, err := c.Resolve([]Import{{Library: "globals", Names: []Selection{{Name: "Value"}}}}, nil)
		if err != nil || f[0].Result != kir.TypeU64 {
			t.Fatal(err)
		}
		want := ""
		if symbol == "c_value" {
			want = "c"
		}
		if f[0].ForeignCPP.LanguageLinkage != want {
			t.Fatal("filtered linkage lost", symbol, f[0].ForeignCPP)
		}
		if !f[0].ForeignCPP.NoThrow {
			t.Fatal("exception specification lost", symbol, f[0].ForeignCPP)
		}
	}
}

func TestFilteredDeclarationStreams(t *testing.T) {
	if nodes, err := discoveryJSONStream([]byte(`{"kind":"NamespaceDecl","name":"one"}{"kind":"NamespaceDecl","name":"two"}`)); err != nil || len(nodes) != 2 {
		t.Fatal(nodes, err)
	}
	if _, err := discoveryJSONStream([]byte(`{"kind":"NamespaceDecl"} broken`)); err == nil {
		t.Fatal("invalid filtered JSON accepted")
	}
	if _, err := discoveryTopLevel([]discoveryNode{{Kind: "CXXRecordDecl", Name: "Owner", Complete: true}, {Kind: "CXXRecordDecl", Name: "Owner", Complete: true}}, "Owner"); err == nil {
		t.Fatal("ambiguous global records accepted")
	}
}
