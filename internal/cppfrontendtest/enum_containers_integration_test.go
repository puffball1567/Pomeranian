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

func TestCPPFrontendEnumContainersLibrary(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	files := enumContainerFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Evaluate", "export function Evaluate", 1) + `export c function EnumCollectionCalls(x:uint64,y:uint64):uint64{return Evaluate(x,y)[518];}`
	dir := writeSourceModules(t, files)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", Library: "enum_collections"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "enum_collections")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"enum_fixture", "PacketU8", "ListU8", "unordered_map", "vector<"} {
		if strings.Contains(string(a.Header), name) || strings.Contains(string(c), name) {
			t.Fatal("private enum containers entered public ABI", name)
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){if(EnumCollectionCalls(x,y)!=5)return 1;for(auto v:enum_collections::Evaluate(x,y))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := enumContainerVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}

func TestCPPFrontendEnumContainersCLI(t *testing.T) {
	p, _ := enumDiscoveryPlan(t)
	d := t.TempDir()
	b, err := json.Marshal(p)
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
	dir := writeSourceModules(t, enumContainerFiles())
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", filepath.Join(dir, "main.kirsrc")}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendEnumContainersTypeOnly(t *testing.T) {
	discoverEnumCatalog(t)
	for _, typ := range []string{`Array<E>`, `Map<string,E>`, `Array<Map<int64,E>>`, `(v:Array<E>)=>Map<string,E>`} {
		t.Run(typ, func(t *testing.T) {
			files := map[string]string{"types.kirsrc": `type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export type Data=` + typ + `;`, "main.kirsrc": `import type {Data} from "./types.kirsrc";function Unused(v:Data):Data{return v;}function result():int64{return 42;}`}
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}

func TestCPPFrontendEnumContainersABIBoundaries(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	for _, typ := range []string{"Types.ListU8", "Types.TableU8", "Types.PacketU8"} {
		files := enumContainerFiles()
		files["main.kirsrc"] = `import type * as Types from "./types.kirsrc";export function Copy(v:` + typ + `):` + typ + `{return v;}`
		dir := writeSourceModules(t, files)
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", Library: "invalid_enum_api"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("private enum container entered public native ABI", typ)
		}
	}
}
