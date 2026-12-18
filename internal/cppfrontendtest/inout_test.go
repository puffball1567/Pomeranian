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

func TestCPPFrontendInOutDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout.c", "testdata/inout.cpp")
	data, err := generateCPPImport(t, inoutSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, inoutBindings())})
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
		for _, half := range []uint64{uint64(int8(x) / 2), uint64(int16(x) / 2), uint64(int32(x) / 2), uint64(x / 2), uint64(uint8(x) / 2), uint64(uint16(x) / 2), uint64(uint32(x) / 2), uint64(uint64(x) / 2)} {
			sum += 12*half + 240
		}
		sum += 3 * 4096 * (uint64(uint8(x)/2) + 8)
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/inout.c", "testdata/inout.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match handwritten Go; C/C++ pointer and C++ reference inout results, all integer widths, original input copies, partial writes, zero/4096 arrays, native argument order and discarded calls")
}

func TestCPPFrontendInOutCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, inoutBindings()), inoutSource())
}

func TestCPPFrontendInOutLibrary(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {cValueu8 as Update} from "output";export function Twice(seed:uint8,bias:uint8):uint8{return Update(seed,bias);}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: writeOutCatalog(t, inoutBindings())})
	if err != nil || !strings.Contains(string(cpp), "kir_inout = p0;") || !strings.Contains(string(cpp), "kir_target(&kir_inout, p1)") {
		t.Fatal("inout library emission", err)
	}
}

func TestCPPFrontendInOutRejections(t *testing.T) {
	catalog := writeOutCatalog(t, inoutBindings())
	for _, source := range []string{
		`cValueu8(true,uint8(17));`, `cValueu8(uint16(1),uint8(17));`,
		`cValueu8(uint8(1),uint16(17));`, `cValueu8([uint8(1)],uint8(17));`,
		`cBufferu8(uint8(1),uint8(17));`, `cBufferu8([uint8(1),uint8(2)],uint8(17));`,
		`cBufferu8([uint16(1),uint16(2),uint16(3)],uint8(17));`,
		`cSize0([uint8(1)],uint8(17));`, `cSize4096(repeat(uint8(1),4095),uint8(17));`,
		`cUncountedu8(uint8(1),uint8(17));`,
		`cUncountedu8([uint8(1),uint8(2)],uint8(17));`,
		`cppReferenceu8([uint8(1)],uint8(17));`,
		`cppArrayReferenceu8(uint8(1),uint8(17));`,
		`cppArrayReferenceu8([uint8(1),uint8(2)],uint8(17));`,
	} {
		_, err := generateCPPImport(t, `import cpp {cValueu8,cBufferu8,cSize0,cSize4096,cUncountedu8,cppReferenceu8,cppArrayReferenceu8} from "output";function result():int64{`+source+`return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err == nil {
			t.Fatalf("invalid inout call accepted: %s", source)
		}
	}
}
