package cppbindings

import (
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutomaticBindingDefersToExplicitEntry(t *testing.T) {
	explicit, err := decodeDoc(t, sample())
	if err != nil {
		t.Fatal(err)
	}
	result, err := WithAutomatic(context.Background(), explicit, []AutomaticHeader{
		{Name: "matrix", Header: "unused.hpp", TrustReason: "Reviewed scalar functions."},
	}, []ImportRequest{{Library: "matrix", Name: "Change"}}, DiscoveryOptions{Clang: "unavailable-clang"})
	if err != nil {
		t.Fatal(err)
	}
	functions, err := result.Resolve([]Import{{Library: "matrix", Names: []Selection{{Name: "Change"}}}}, nil)
	if err != nil || len(functions) != 1 || functions[0].ForeignCPP.Symbol != "matrix::change" {
		t.Fatalf("explicit binding lookup changed: %v, %v", functions, err)
	}
}

func TestAutomaticEnumOnlyHeader(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := t.TempDir()
	header := `#include <cstdint>
namespace vendor { enum class Mode : std::uint16_t { Ready = 42 }; }
using PublicMode = vendor::Mode;
`
	if err := os.WriteFile(filepath.Join(dir, "mode.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := WithAutomatic(context.Background(), nil,
		[]AutomaticHeader{{Name: "modes", Header: "mode.hpp", TrustReason: "Reviewed enum type."}},
		[]ImportRequest{{Library: "modes", Name: "PublicMode"}, {Library: "modes", Name: "PublicMode"}},
		DiscoveryOptions{IncludeDirs: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := catalog.enumTypes["modes"]["PublicMode"].typ, kir.NativeEnumType("mode.hpp", "vendor::Mode", kir.TypeU16); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	prelude, err := catalog.Prelude()
	if want := "declare cpp \"modes\" \"PublicMode\" enum CppEnum<\"mode.hpp\",\"vendor::Mode\",uint16> {\"Ready\"};\n"; err != nil ||
		string(prelude) != want || strings.Join(catalog.Headers(), ",") != "mode.hpp" {
		t.Fatalf("enum-only transport or header dependency: %s, %v, %v", prelude, catalog.Headers(), err)
	}
}

func TestAutomaticInlineEnumImports(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_enum_imports")
	catalog, err := WithAutomatic(context.Background(), nil,
		[]AutomaticHeader{{Name: "modes", Header: "api.hpp", Namespace: "app", TrustReason: "Reviewed enum API."}},
		[]ImportRequest{{Library: "modes", Name: "PublicMode"}, {Library: "modes", Name: "Mode"},
			{Library: "modes", Name: "advance"}},
		DiscoveryOptions{IncludeDirs: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	want := kir.NativeEnumType("api.hpp", "app::v1::Mode", kir.TypeU16)
	for _, name := range []string{"Mode", "PublicMode"} {
		if got := catalog.enumTypes["modes"][name].typ; got != want {
			t.Fatalf("C++ type %s: got %s, want %s", name, got, want)
		}
	}
	function := catalog.libraries["modes"]["advance"]
	if function.Result != want || len(function.Parameters) != 1 || function.Parameters[0].Type != want {
		t.Fatalf("unexpected enum function signature: %+v", function)
	}
}
