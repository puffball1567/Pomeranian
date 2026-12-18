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

func TestCPPFrontendOutMixedDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/out_mixed.c", "testdata/out_mixed.cpp")
	data, err := generateCPPImport(t, outMixedSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, outMixedBindings())})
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
		for mode := 0; mode < 3; mode++ {
			var status int32
			var tail, count uint64
			switch mode {
			case 0:
				tail = 22
				count = 3
			case 1:
				status = -17
			case 2:
				status = 29
				tail = 13
				count = 1
			}
			for _, v := range []uint64{uint64(int8(x)), uint64(int16(x)), uint64(int32(x)), uint64(x), uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)} {
				var data uint64
				if mode == 0 {
					data = 3 * v
				}
				if mode == 2 {
					data = v
				}
				sum += 3 * (2*(data+tail+count) + uint64(status))
			}
			for _, n := range []uint64{0, 4092} {
				var data, written uint64
				if mode == 0 {
					data = n * uint64(uint8(x))
					written = n
				}
				if mode == 2 && n != 0 {
					data = uint64(uint8(x))
					written = 1
				}
				sum += 3 * (data + written + tail + uint64(status))
			}
			sum += count
		}
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/out_mixed.c", "testdata/out_mixed.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match Go; C/C++ buffer and scalar outputs, C++ references, independent capacities, zero/4092 extents and copies")
}

func TestCPPFrontendOutMixedCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, outMixedBindings()), outMixedSource())
}

func TestCPPFrontendOutMixedLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {refStatusu8 as Read} from "output";export function Batch(x:uint8):{status:int32;value:{data:[3]uint8;tail:[2]uint16;written:uint32}}{return Read(x,int32(0));}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, outMixedBindings())})
	if err != nil || !strings.Contains(string(cpp), "std::uint32_t&") {
		t.Fatal("mixed library emission", err)
	}
}
