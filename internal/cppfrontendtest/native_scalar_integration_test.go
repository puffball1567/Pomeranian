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

func TestCPPFrontendNativeScalarsModules(t *testing.T) {
	catalog := nativeScalarCatalog(t)
	m := standardTextModule(t, map[string]string{
		"worker.kirsrc": strings.Replace(nativeScalarSource, "function Evaluate", "export function Evaluate", 1),
		"main.kirsrc":   `import {Evaluate as Work} from "./worker.kirsrc";function Evaluate(x:uint64,y:uint64,a:uint32,b:uint32):[27]uint64{return Work(x,y,a,b);}function result():int64{return int64(Evaluate(20,22,0,0)[26])+39;}`,
	}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	input, want := nativeScalarVectors()
	checkMapNativeModes(t, nativeScalarHarness(t, m), input, want, []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendNativeScalarsCLI(t *testing.T) {
	// The fixture gate runs before declaration discovery or native compilation.
	nativeScalarCatalog(t)
	d := t.TempDir()
	plan, err := json.Marshal(nativeScalarPlan())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "plan.json")
	if err = os.WriteFile(path, plan, 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic, output bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", path, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path = filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(d, "main.kirsrc")
	if err = os.WriteFile(source, []byte(nativeScalarSource), 0600); err != nil {
		t.Fatal(err)
	}
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendNativeScalarsLibrary(t *testing.T) {
	catalog := nativeScalarCatalog(t)
	source := strings.Replace(nativeScalarSource, "function Evaluate", "export function Evaluate", 1) + `export c function ScalarReleased(x:uint64,y:uint64,a:uint32,b:uint32):uint64{return Evaluate(x,y,a,b)[26];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir", Library: "scalar_values"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "scalar_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "kir_native_owner") {
		t.Fatal("private owner escaped public header")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){if(ScalarReleased(x,y,a,b)!=3)return 1;for(auto v:scalar_values::Evaluate(x,y,a,b))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := nativeScalarVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}
