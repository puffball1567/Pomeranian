package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func namespaceImportFreestandingCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, namespaceImportFreestandingFiles())
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<source_fn_0()<<'\\n';}\n")...)
}

func namespaceImportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`import * from "./value.kirsrc";`,
		`import * as API,{Value} from "./value.kirsrc";`,
		`import {Value},* as API from "./value.kirsrc";`,
		`import * as API from "./value.kirsrc";import {Value as API} from "./value.kirsrc";`,
		`import Default,* as Default from "./value.kirsrc";`,
		`import * as API from "./value.kirsrc";import * as API from "./value.kirsrc";`,
		`import * as API from "./value.kirsrc";const API:int64=1;`,
		`import * as API from "./value.kirsrc";type API=int64;`,
		`import * as API from "./value.kirsrc";function API():int64{return 1;}`,
		`import * as API from "./value.kirsrc";function F(API:int64):int64{return API;}`,
		`import * as API from "./value.kirsrc";function F():int64{const API=1;return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{let {Value:API}={Value:1};return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{let {API}={API:1};return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{let [API]=[1];return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{const f=(API:int64):int64=>1;return f(1);}`,
		`import * as API from "./value.kirsrc";function F():int64{for(const API of [1,2]){}return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{try{return 1;}catch(API){return 2;}}`,
		`import * as API from "./value.kirsrc";function F():int64{return API.Secret;}`,
		`import * as API from "./value.kirsrc";function F():int64{return API.Unknown();}`,
		`import * as API from "./value.kirsrc";function F():int64{const x=API;return 1;}`,
		`import * as API from "./value.kirsrc";function F():int64{return API["Value"];}`,
		`import * as API from "./value.kirsrc";const x:API.Value=1;`,
		`import type * as API from "./value.kirsrc";function F():int64{return API.Value;}`,
		`import type * as API from "./value.kirsrc";function F():int64{return API.default();}`,
		`import type * as API from "./value.kirsrc";type X=[API.Value]int64;`,
		`import * as API from "./value.kirsrc";type X=API.SecretType;`,
		`import * as API from "./value.kirsrc";function F():int64{let API.Value=1;return 1;}`,
		`import * as API from "./value.kirsrc";export {API as X,API as X};`,
		`export * as API from "./value.kirsrc";export * as API from "./value.kirsrc";`,
		`import * as API from "./value.kirsrc";function F():int64{return API.Value.Nope;}`,
	} {
		cases = append(cases, map[string]string{"value.kirsrc": `export type Number=int64;type SecretType=boolean;export const Value:int64=7;const Secret:int64=9;export default function F():int64{return Value;}`, "main.kirsrc": source + `function result():int64{return 42;}`})
	}
	cases = append(cases, map[string]string{"main.kirsrc": `import * as Other from "./other.kirsrc";export function result():int64{return Other.Value;}`, "other.kirsrc": `import * as Main from "./main.kirsrc";export const Value:int64=1;`})
	limit := starModuleExportLimitFiles(false)
	limit["main.kirsrc"] = `import * as API from "./aliases.kirsrc";import * as Extra from "./extra.kirsrc";function result():int64{return API.N4095;}`
	cases = append(cases, limit)
	return cases
}

func namespaceImportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	limit := starModuleExportLimitFiles(false)
	limit["main.kirsrc"] = `import * as API from "./aliases.kirsrc";function result():int64{return API.N4095;}`
	valid := []map[string]string{namespaceImportFiles(), namespaceImportFreestandingFiles(), limit,
		{"value.kirsrc": `type Number=int64;export type {Number as default};export const Value:int64=7;`, "main.kirsrc": `import type Number,* as Types from "./value.kirsrc";type Pair=[2]Types.default;const xs:Pair=[3,4];function result():Number{return xs[0]+xs[1];}`},
		{"value.kirsrc": `const Secret:int64=7;`, "main.kirsrc": `import * as Empty from "./value.kirsrc";function result():int64{return 42;}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range namespaceImportBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testNamespaceImportRejections(t *testing.T) {
	for i, c := range namespaceImportCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid namespace import accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid namespace import rejected", i, err, diag)
		}
	}
	// Renaming a namespace must not change its public-member resolution.
	files := namespaceImportFiles()
	files["main.kirsrc"] = strings.ReplaceAll(files["main.kirsrc"], "API", "Public")
	standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
}

func testNamespaceImportCompilerMemory(t *testing.T) {
	inputs := namespaceImportCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d namespace compiler inputs: 5 valid graphs and %d rejected syntax/scope/visibility/limit/dependency cases", len(inputs), len(inputs)-5)
}
