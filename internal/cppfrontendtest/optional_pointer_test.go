package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendOptionalPointerDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/optional_pointer.c", "testdata/optional_pointer.cpp")
	data, err := generateCPPImport(t, optionalPointerSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalPointerBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing Evaluate")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+symbol+"(x)<<'\\n';}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err = os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807, -2147483648, 2147483647, -32768, 32767, -128, 127, 255, 65535, 4294967295}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		var sum uint64
		for _, v := range []uint64{uint64(int8(x)), uint64(int16(x)), uint64(int32(x)), uint64(x), uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)} {
			sum += 4 * (3*v + 20)
		}
		sum += 4 * (4093*uint64(uint8(x)) + 20)
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/optional_pointer.c", "testdata/optional_pointer.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match Go; C/C++ scalar and optional pointer results, absent/present values, zero/4095 extents, copy independence and discarded calls")
}

func TestCPPFrontendOptionalPointerCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, optionalPointerBindings()), optionalPointerSource())
}

func TestCPPFrontendOptionalPointerLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cConstMaybeValueu8 as Read} from "output";export function Lookup(x:uint8):{present:boolean;value:uint8}{return Read(x,int32(1));}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, optionalPointerBindings())})
	if err != nil || !strings.Contains(string(cpp), "if (kir_pointer == nullptr) return kir_copy;") {
		t.Fatal("pointer library emission", err)
	}
}
