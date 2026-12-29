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

func TestCPPFrontendPointerInputDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/pointer_input.c", "testdata/pointer_input.cpp")
	data, err := generateCPPImport(t, pointerInputSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, pointerInputBindings())})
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
			sum += 2 * (7*v + 50)
		}
		sum += 2 * 4096 * uint64(uint8(x))
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/pointer_input.c", "testdata/pointer_input.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match handwritten Go; scalar, optional and uncounted array pointers, all integer widths, C/C++ templates, returned input copies, output-first calls, zero/4096 extents and single evaluation")
}

func TestCPPFrontendPointerInputCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, pointerInputBindings()), pointerInputSource())
}

func TestCPPFrontendPointerInputLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cMaybeEchou8 as Echo} from "output";export function Lookup(input:{present:boolean;value:uint8}):{present:boolean;value:uint8}{return Echo(input);}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, pointerInputBindings())})
	if err != nil || !strings.Contains(string(cpp), "kir_target((p0.F0 ? &p0.F1 : nullptr))") {
		t.Fatal("pointer input library", err)
	}
}

func TestCPPFrontendPointerInputRejections(t *testing.T) {
	catalog := writeOutCatalog(t, pointerInputBindings())
	for _, source := range []string{
		`cReadu8("bad");`, `cReadu8([uint8(1)]);`, `cReadu8({present:true,value:uint8(1)});`,
		`cMaybeu8(uint8(1));`, `cMaybeu8({value:uint8(1)});`, `cMaybeu8({present:uint8(1),value:uint8(1)});`,
		`const value:{present:boolean;value:uint16}={present:true,value:1}; cMaybeu8(value);`, `cMaybeu8({present:true,value:uint8(1),extra:1});`,
		`cSumu8([uint8(1),uint8(2)]);`, `const values:uint16[3]=[1,2,3]; cSumu8(values);`,
		`cSumu8(uint8(1));`, `cEmpty([uint8(1)]);`,
	} {
		_, err := generateCPPImport(t, `import cpp {cReadu8,cMaybeu8,cSumu8,cEmpty} from "output";function result():int64{`+source+`return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err == nil {
			t.Fatalf("invalid pointer input accepted: %s", source)
		}
	}
}
