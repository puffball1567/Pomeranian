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

func TestCPPFrontendOptionalArrayInputDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/optional_array_input.c", "testdata/optional_array_input.cpp")
	data, err := generateCPPImport(t, optionalArrayInputSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalArrayInputBindings())})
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
			sum += 2 * (3*v + 137)
		}
		sum += 2 * (165 + 4095*uint64(uint8(x)))
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/optional_array_input.c", "testdata/optional_array_input.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match handwritten Go; absent/present arrays, counted and uncounted C/C++ pointers, present empty sentinels, 4095 elements, result copies and source evaluation order")
}

func TestCPPFrontendOptionalArrayInputCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, optionalArrayInputBindings()), optionalArrayInputSource())
}

func TestCPPFrontendOptionalArrayInputLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cEchoEmpty as Echo} from "output";export function Lookup(input:{present:boolean;value:[0]uint8}):{present:boolean;value:[0]uint8}{return Echo(input);}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, optionalArrayInputBindings())})
	if err != nil || !strings.Contains(string(cpp), "kir_empty_p0{};") || !strings.Contains(string(cpp), "kir_target((p0.F0 ? &kir_empty_p0 : nullptr))") {
		t.Fatal("optional empty library emission", err)
	}
}

func TestCPPFrontendOptionalArrayInputRejections(t *testing.T) {
	catalog := writeOutCatalog(t, optionalArrayInputBindings())
	for _, source := range []string{
		`cSumu8([uint8(1),uint8(2),uint8(3)]);`,
		`cSumu8({present:true,value:[uint8(1),uint8(2)]});`,
		`const words:uint16[3]=[1,2,3];cSumu8({present:true,value:words});`,
		`cSumu8({present:uint8(1),value:[uint8(1),uint8(2),uint8(3)]});`,
		`cCountedu8({present:true,value:[uint8(1),uint8(2)]});`,
		`cCountedu8({present:true,value:uint8(1)});`,
		`cEmpty({present:true,value:[uint8(1)]});`,
		`cCountedLarge({present:true,value:repeat(uint8(1),4096)});`,
	} {
		_, err := generateCPPImport(t, `import cpp {cSumu8,cCountedu8,cEmpty,cCountedLarge} from "output";function result():int64{`+source+`return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err == nil {
			t.Fatalf("invalid optional array input accepted: %s", source)
		}
	}
}
