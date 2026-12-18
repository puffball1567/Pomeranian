package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendInOutStringsDifferential(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout.c", "testdata/string_inout.cpp")
	catalog := writeOutCatalog(t, inoutStringBindings())
	data, err := generateCPPImport(t, inoutStringSource, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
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
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807, -2147483648, 2147483647, -1, 0, 1, 255, 65535, 4294967295, 9}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		original := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + strconv.FormatInt(x, 10) + "\x00Z"
		suffix := "!\x00?"
		changed := original + suffix
		all := []string{changed, "a\x00z" + suffix, suffix}
		partial := []string{changed, "a\x00z", ""}
		var total uint64 = uint64(len(changed))
		for _, value := range append([]string{changed}, append(all, partial...)...) {
			for _, b := range []byte(value) {
				total += uint64(b)
			}
		}
		fmt.Fprintln(&want, int64(total))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/inout.c", "testdata/string_inout.cpp", input.String(), want.String())
	t.Log("212 inputs x five configurations match handwritten Go; owning string and fixed string-array references, long and embedded-NUL values, zero-length arrays, partial writes and unchanged sources")
}

func TestCPPFrontendInOutStringsCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, inoutStringBindings()), inoutStringSource)
}

func TestCPPFrontendInOutStringsRejections(t *testing.T) {
	catalog := writeOutCatalog(t, inoutStringBindings())
	for _, call := range []string{
		`Append(uint8(1),"!");`, `Append("x",uint8(1));`,
		`AppendWords(["x"],"!");`, `PartialWords(["x","y","z","w"],"!");`,
		`EmptyWords(["x"],"!");`,
	} {
		_, err := generateCPPImport(t, `import cpp {Append,AppendWords,PartialWords,EmptyWords} from "output";function result():int64{`+call+`return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err == nil {
			t.Fatalf("invalid string inout call accepted: %s", call)
		}
	}
}
