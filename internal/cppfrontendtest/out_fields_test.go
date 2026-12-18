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

func TestCPPFrontendOutFieldsDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/out_fields.c", "testdata/out_fields.cpp")
	data, err := generateCPPImport(t, outFieldsSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, outFieldsBindings())})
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
			var second uint64
			switch mode {
			case 0:
				second = 7
			case 1:
				status = -17
			case 2:
				status = 29
				second = 9
			}
			for _, v := range []uint64{uint64(int8(x)), uint64(int16(x)), uint64(int32(x)), uint64(x), uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)} {
				if mode != 0 {
					v = 0
				}
				sum += 2 * (2*(v+second) + uint64(status))
			}
			var reverse, kept uint64
			if mode == 0 {
				reverse = uint64(x)
				kept = uint64(int8(x))
			}
			sum += 2*(uint64(status)+reverse+second) + kept + second
		}
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/out_fields.c", "testdata/out_fields.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match handwritten Go; mixed-width outputs, explicit field order, status preservation, zero/partial writes, copies and call order")
}

func TestCPPFrontendOutFieldsCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, outFieldsBindings()), outFieldsSource())
}

func TestCPPFrontendOutFieldsLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cStatusi8 as Read} from "output";export function ReadPair(x:int8):{status:int32;value:{zeta:int8;alpha:uint64}}{return Read(x,int32(0));}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, outFieldsBindings())})
	if err != nil || !strings.Contains(string(cpp), "kir_output.") {
		t.Fatal("fields library emission", err)
	}
}
