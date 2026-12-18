package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func namespaceExportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{namespaceExportFiles(), namespaceExportFreestandingFiles(), namespaceExportMixedFiles(true), namespaceExportMixedFiles(false), namespaceExportLimitFiles(false),
		{"base.kirsrc": `export type Word=int64;export const N:int64=1;`, "api.kirsrc": `export type * as default from "./base.kirsrc";`, "main.kirsrc": `import Types from "./api.kirsrc";type Word=Types.Word;function result():Word{return 1;}`},
		{"base.kirsrc": `const Secret:int64=1;`, "api.kirsrc": `export * as Empty from "./base.kirsrc";`, "main.kirsrc": `import {Empty} from "./api.kirsrc";function result():int64{return 0;}`},
	}
	for _, middle := range []string{`import type {NS} from "./api.kirsrc";export {NS};`, `export type {NS} from "./api.kirsrc";`, `export type * from "./api.kirsrc";`, `import {NS} from "./api.kirsrc";export type {NS};`} {
		valid = append(valid, map[string]string{"base.kirsrc": `export type Word=int64;export const N:int64=1;`, "api.kirsrc": `export * as NS from "./base.kirsrc";`, "filtered.kirsrc": middle, "main.kirsrc": `import {NS} from "./filtered.kirsrc";type W=NS.Word;function result():W{return 1;}`})
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range namespaceExportBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testNamespaceExportRejections(t *testing.T) {
	for i, c := range namespaceExportCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid namespace export accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid namespace export rejected", i, err, diag)
		}
	}
	dir := writeSourceModules(t, map[string]string{"base.kirsrc": `export const N:int64=1;`, "main.kirsrc": `export * as API from "./base.kirsrc";`})
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Library: "namespace_only"}, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "at least one export") {
		t.Fatal("namespace export created native public API", err)
	}
}

func testNamespaceExportCompilerMemory(t *testing.T) {
	inputs := namespaceExportCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d namespace-export compiler inputs: 11 valid graphs and %d rejected syntax/scope/visibility/limit/dependency cases", len(inputs), len(inputs)-11)
}
