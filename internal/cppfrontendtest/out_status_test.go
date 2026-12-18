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

func TestCPPFrontendOutStatusDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/out_status.c", "testdata/out_status.cpp")
	data, err := generateCPPImport(t, outStatusSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, outStatusBindings())})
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
			status := int32(0)
			if mode == 1 {
				status = -17
			}
			if mode == 2 {
				status = 29
			}
			for _, v := range []uint64{uint64(int8(x)), uint64(int16(x)), uint64(int32(x)), uint64(x), uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)} {
				scalar := v
				array := [3]uint64{}
				if mode == 1 {
					scalar = 0
				}
				if mode == 0 {
					array = [3]uint64{v, v, v}
				}
				if mode == 2 {
					array[2] = v
				}
				sum += 2 * (uint64(status) + scalar + uint64(status) + v + 7 + array[0] + array[1] + array[2])
			}
			large := [4095]uint8{}
			if mode == 0 {
				for i := range large {
					large[i] = uint8(x)
				}
			}
			if mode == 2 {
				large[len(large)-1] = uint8(x)
			}
			sum += 4 * uint64(status)
			for _, v := range large {
				sum += 2 * uint64(v)
			}
			if mode != 1 {
				sum += uint64(uint8(x))
			}
		}
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/out_status.c", "testdata/out_status.cpp", input.String(), want.String())
	t.Log("212 inputs x five modes match Go; all eight status and output integer types, three write/status paths, exact 0/4095 capacities, records, copies and call order")
}

func TestCPPFrontendOutStatusCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, outStatusBindings()), outStatusSource())
}

func TestCPPFrontendOutStatusLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cValueu8} from "output";export function Read(x:uint8):{status:int32;value:uint8}{return cValueu8(x,int32(0));}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, outStatusBindings())})
	if err != nil || !strings.Contains(string(cpp), "kir_status") {
		t.Fatal("status library emission", err)
	}
}
