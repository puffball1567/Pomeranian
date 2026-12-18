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

func TestCPPFrontendArgumentOrderDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/argument_order.c", "testdata/argument_order.cpp")
	data, err := generateCPPImport(t, argumentOrderSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, argumentOrderBindings())})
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
			sum += 3 * (13 + 7 + v + 17 + 3)
		}
		sum += 3 * (13 + 1 + uint64(uint8(x)) + 29 + 17 + 3 + 17 + 29 + 17)
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/argument_order.c", "testdata/argument_order.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match Go; reordered C/C++ scalar/reference/buffer outputs, count-before-pointer, truncation, zero capacity, source evaluation order and NUL-containing strings")
}

func TestCPPFrontendArgumentOrderCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, argumentOrderBindings()), argumentOrderSource())
}

func TestCPPFrontendArgumentOrderLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {refu8 as Read} from "output";export function Batch(input:[3]uint8):{status:int32;value:{data:[3]uint8;tail:[2]uint16;written:uint32}}{return Read(input,uint8(13));}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, argumentOrderBindings())})
	if err != nil || !strings.Contains(string(cpp), "std::uint32_t&, std::size_t, const std::uint8_t*") {
		t.Fatal("reordered library emission", err)
	}
}
