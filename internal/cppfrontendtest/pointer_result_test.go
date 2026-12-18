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

func TestCPPFrontendPointerResultDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/pointer_result.c", "testdata/pointer_result.cpp")
	data, err := generateCPPImport(t, pointerResultSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, pointerResultBindings())})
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
			sum += 6 * (v + 7 + 11)
		}
		sum += 4 * (4094*uint64(uint8(x)) + 7 + 11)
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/pointer_result.c", "testdata/pointer_result.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match Go; C/C++ mutable/const pointer copying, input-backed results, zero/4096 extents, null empty results and independent copies")
}

func TestCPPFrontendPointerResultCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, pointerResultBindings()), pointerResultSource())
}

func TestCPPFrontendPointerResultLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cConstu8 as Read} from "output";export function Bytes(x:uint8):[3]uint8{return Read(x);}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, pointerResultBindings())})
	if err != nil || !strings.Contains(string(cpp), "if (kir_pointer == nullptr) kir_trap();") {
		t.Fatal("pointer library emission", err)
	}
}
