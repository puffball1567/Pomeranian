package cppfrontendtest

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func moduleGenericCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{moduleGenericFiles(true), moduleGenericFiles(false),
		{"main.kirsrc": `export function Identity<T>(value:T):T{return value;}function result():int64{return Identity(42);}`},
		{"core.kirsrc": `const Value:int64=7;export default function Pick<T extends integer>(head:T,tail:T=head):T{return tail;}export type Word=int64;`, "main.kirsrc": `import Pick,* as API from "./core.kirsrc";import type * as Types from "./core.kirsrc";function result():Types.Word{return Pick<Types.Word>(7)+API.default(1);}`},
		{"core.kirsrc": `export default function Empty<T>(values:Array<T>=[]):Array<T>{return values;}`, "api.kirsrc": `export {default} from "./core.kirsrc";`, "main.kirsrc": `import * as API from "./api.kirsrc";function result():int64{return len(API.default<string>());}`},
		{"core.kirsrc": `export function Identity<T>(value:T):T{return value;}export {Identity as Alias};`, "api.kirsrc": `import {Identity} from "./core.kirsrc";export default Identity;export {Identity as Apply};`, "main.kirsrc": `import Apply,* as API from "./api.kirsrc";import {Alias} from "./core.kirsrc";function result():int64{return Apply(1)+API.Apply(2)+Alias(3);}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range moduleGenericBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testModuleGenericRejections(t *testing.T) {
	for i, c := range moduleGenericCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid module generic accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid module generic rejected", i, err, diag)
		}
	}
	for _, source := range []string{
		`export function Identity<T>(value:T):T{return value;}`,
		`export default function Identity<T>(value:T):T{return value;}`,
		`function Identity<T>(value:T):T{return value;}export {Identity};`,
	} {
		if out, _, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`); err == nil || len(out) != 0 {
			t.Fatal("stdin-only source publication admitted")
		}
	}
	dir := writeSourceModules(t, map[string]string{
		"core.kirsrc": `export function Identity<T>(value:T):T{return value;}`,
		"main.kirsrc": `import {Identity} from "./core.kirsrc";function result():int64{return Identity(42);}`,
	})
	options := sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}
	if out, err := sourcecompiler.Generate(context.Background(), options, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "generic") {
		t.Fatal("unresolved source templates escaped freestanding profile", err)
	}
	options.Freestanding = false
	dir = writeSourceModules(t, moduleGenericFiles(true))
	options.SourceFile = filepath.Join(dir, "main.kirsrc")
	options.Library = "only_generics"
	if out, err := sourcecompiler.Generate(context.Background(), options, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "at least one export") {
		t.Fatal("source generic silently created native template API", err)
	}
}

func testModuleGenericCompilerMemory(t *testing.T) {
	inputs := moduleGenericCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d generic module compiler inputs: 6 valid graphs and %d rejected scope/signature/inference/constraint/publication cases", len(inputs), len(inputs)-6)
}
