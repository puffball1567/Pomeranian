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

func TestCPPFrontendNativeTypeModulesLibrary(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	files := nativeTypeModuleFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Evaluate", "export function Evaluate", 1) + `export c function NativeTypeReleased(x:uint64,y:uint64):uint64{return Evaluate(x,y)[85];}`
	dir := writeSourceModules(t, files)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", Library: "native_types"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "native_types")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"enum_cells", "enum_fixture", "kir_native_owner", "ActionU64", "Holder"} {
		if strings.Contains(string(a.Header), name) || strings.Contains(string(c), name) {
			t.Fatal("source/native type alias leaked into public native ABI", name)
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){if(NativeTypeReleased(x,y)!=1)return 1;for(auto v:native_types::Evaluate(x,y))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := nativeTypeModuleVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}

func TestCPPFrontendNativeTypeModulesCLI(t *testing.T) {
	enumOperationsCatalog(t)
	d := t.TempDir()
	plan, err := json.Marshal(enumOperationsPlan())
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "plan.json")
	if err = os.WriteFile(p, plan, 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic, output bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", p, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	dir := writeSourceModules(t, nativeTypeModuleFiles())
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", filepath.Join(dir, "main.kirsrc")}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendNativeTypeModulesTypeOnly(t *testing.T) {
	enumOperationsCatalog(t)
	for _, tc := range []struct{ name, definition, body string }{
		{"enum", `export type Mode=CppEnum<"native_enum_cells.hpp","enum_fixture::U8",uint8>;`, `function Unused(value:Types.Mode):Types.Mode{return value;}`},
		{"callback", `type Mode=CppEnum<"native_enum_cells.hpp","enum_fixture::U8",uint8>;export type Action=(value:Mode)=>Mode;`, `function Unused(value:Types.Action):Types.Action{return value;}`},
		{"record", `type Mode=CppEnum<"native_enum_cells.hpp","enum_fixture::U8",uint8>;export type Row={pair:[2]Mode};`, `function Unused(value:Types.Row):Types.Row{return value;}`},
		{"owner", `export type Owner=CppObject<"native_enum_cells.hpp","enum_cells::Holder">;`, `function Unused(value:Types.Owner):Types.Owner{return value;}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"types.kirsrc": tc.definition, "main.kirsrc": `import type * as Types from "./types.kirsrc";` + tc.body + `function result():int64{return 42;}`}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
