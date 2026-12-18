package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendEnumOperationsModules(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	worker := strings.Replace(enumOperationsSource(), "function Evaluate", "export function Evaluate", 1)
	m := standardTextModule(t, map[string]string{"worker.kirsrc": worker, "main.kirsrc": `import {Evaluate as Work} from "./worker.kirsrc";function Evaluate(x:uint64,y:uint64):[64]uint64{return Work(x,y);}function result():int64{return int64(Evaluate(20,22)[63])+36;}`}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	input, want := enumOperationsVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendEnumOperationsLibrary(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	source := strings.Replace(enumOperationsSource(), "function Evaluate", "export function Evaluate", 1) + `export c function EnumResources(x:uint64,y:uint64):uint64{return Evaluate(x,y)[63];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir", Library: "enum_operations"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "enum_operations")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "enum_cells") || strings.Contains(string(a.Header), "enum_fixture") || strings.Contains(string(c), "enum_cells") {
		t.Fatal("private native representation escaped public ABI")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){if(EnumResources(x,y)!=6)return 1;for(auto v:enum_operations::Evaluate(x,y))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := enumOperationsVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}

func TestCPPFrontendEnumOperationsCLI(t *testing.T) {
	enumOperationsCatalog(t)
	d := t.TempDir()
	b, err := json.Marshal(enumOperationsPlan())
	if err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(d, "selections.json")
	if err = os.WriteFile(plan, b, 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic, output bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", plan, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(d, "main.kirsrc")
	if err = os.WriteFile(source, []byte(enumOperationsSource()), 0600); err != nil {
		t.Fatal(err)
	}
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
