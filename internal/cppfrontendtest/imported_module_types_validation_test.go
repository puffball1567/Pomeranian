package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func importedModuleTypeFreestandingCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, importedModuleTypeFreestandingFiles())
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<source_fn_0()<<'\\n';}\n")...)
}

func importedModuleTypeBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`import type {Secret} from "./types.kirsrc";`,
		`import type {Width} from "./values.kirsrc";`,
		`import type {F} from "./values.kirsrc";`,
		`import type {ByteTable as X,Message as X} from "./types.kirsrc";`,
		`import {ByteTable as X} from "./types.kirsrc";import {Width as X} from "./values.kirsrc";`,
		`import type {ByteTable} from "./types.kirsrc";type ByteTable=int64;`,
		`import type {Counter} from "./types.kirsrc";const Counter:int64=1;`,
		`import type {Counter} from "./types.kirsrc";function Counter():int64{return 1;}`,
		`import type {Counter} from "./types.kirsrc";function Bad():int64{return Counter;}`,
		`import type {Counter as usize} from "./types.kirsrc";`,
		`export type T=int64;export const T:int64=1;`,
		`export type T=int64;export {T};`,
		`export type T=int64;export type T=int64;`,
		`type T=int64;function F():int64{return 1;}export {T as X,F as X};`,
		`type T=int64;const T:int64=1;export {T};`,
		`export {Counter as X,ByteTable as X} from "./types.kirsrc";`,
		`export {Counter as X} from "./types.kirsrc";export {Width as X} from "./values.kirsrc";`,
		`export {Width as X} from "./values.kirsrc";export {Counter as X} from "./types.kirsrc";`,
		`export type Counter=int64;export {Counter} from "./types.kirsrc";`,
		`function F():void{export type Local=int64;}`,
		`export type Generic<T>=T;`,
		`export type Owner=Box<Array<string>>;`,
		`export type Borrow={view:Ref<int64>};`,
		`export type Callback=(x:int64)=>Box<int64>;`,
		`export type Native=(value:CppObject<"native.hpp","Thing">)=>int64;`,
		`export type Rows=[Missing]int64;`,
		`export type A=B;type B=A;`,
	} {
		cases = append(cases, map[string]string{"types.kirsrc": moduleTypeDefinitions, "values.kirsrc": `export const Width:int64=4;export function F():int64{return Width;}`, "api.kirsrc": source + `export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
	}
	cases = append(cases, map[string]string{"main.kirsrc": `import type {T} from "./cycle.kirsrc";export type A=T;function result():int64{return 0;}`, "cycle.kirsrc": `import type {A} from "./main.kirsrc";export type T=A;`})
	return cases
}

func importedModuleTypeCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{importedModuleTypeFiles(), importedModuleTypeFreestandingFiles(), {"types.kirsrc": moduleTypeDefinitions, "main.kirsrc": `import type {Real,Complex} from "./types.kirsrc";function R(x:Real):Real{return x;}function Z(x:Complex):Complex{return x;}function result():int64{return 42;}`}}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range importedModuleTypeBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testImportedModuleTypeRejections(t *testing.T) {
	for i, c := range importedModuleTypeCompilerInputs(t) {
		if !c.reject {
			continue
		}
		if out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid type import/publication accepted", i, err, diag)
		}
	}
	if out, _, err := invoke(t, buildFrontend(t), `export type N=int64;function result():N{return 42;}`); err == nil || len(out) != 0 {
		t.Fatal("stdin-only public type admitted")
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `export type N=int64;`})
	if out, _, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.kirsrc"), "--library"); err == nil || len(out) != 0 {
		t.Fatal("type-only source API silently became a native library API")
	}
}

func testImportedModuleTypeCompilerMemory(t *testing.T) {
	inputs := importedModuleTypeCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: 3 valid type-import graphs and %d rejected visibility/kind/type/scope/dependency cases", len(inputs), len(inputs)-3)
}
