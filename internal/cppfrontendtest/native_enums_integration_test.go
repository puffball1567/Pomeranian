package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeEnumsModules(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	worker := strings.Replace(nativeEnumSource(), "function Evaluate", "export function Evaluate", 1) + `export function Make(value:uint8):EU8{return enumFromValue<EU8>(value);}`
	main := `import {Make,Evaluate as Work} from "./worker.kirsrc";function Evaluate(x:uint64,y:uint64):[179]uint64{const value=Make(uint8(x));if(enumValue(value)!=uint8(x)){return Work(0,0);}return Work(x,y);}function result():int64{return int64(Evaluate(20,22)[178])+40;}`
	m := standardTextModule(t, map[string]string{"worker.kirsrc": worker, "main.kirsrc": main}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	input, want := nativeEnumVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
func TestCPPFrontendNativeEnumsCLI(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	d := t.TempDir()
	source := filepath.Join(d, "main.kirsrc")
	if err := os.WriteFile(source, []byte(nativeEnumSource()), 0600); err != nil {
		t.Fatal(err)
	}
	var output, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", catalog, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
func TestCPPFrontendNativeEnumsLibrary(t *testing.T) {
	checkNativeEnumLibrary(t, nativeEnumCatalog(t))
}
func checkNativeEnumLibrary(t *testing.T, catalog string) {
	t.Helper()
	source := strings.Replace(nativeEnumSource(), "function Evaluate", "export function Evaluate", 1) + `export c function EnumCode(x:uint64,y:uint64):uint64{return Evaluate(x,y)[176];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir", Library: "enum_values"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "enum_values")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "enum_fixture") || strings.Contains(string(c), "enum_fixture") {
		t.Fatal("private native enum leaked into public ABI")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){if(EnumCode(x,y)!=258)return 1;for(auto v:enum_values::Evaluate(x,y))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := nativeEnumVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}
