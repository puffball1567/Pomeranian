package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func moduleOverloadCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{moduleOverloadFiles(true), moduleOverloadFiles(false),
		{"core.kirsrc": `export default function F(value:int64=7):int64{return value;}function F(value:boolean):int64{return value?1:0;}`, "main.kirsrc": `import F,* as API from "./core.kirsrc";function result():int64{return F()+API.default(true);}`},
		{"main.kirsrc": `export function F(value:int64):int64{return value;}function F(value:boolean):int64{return value?1:0;}function result():int64{return F(int64(42));}`},
		{"core.kirsrc": `function F(value:int64):int64{return value;}function F(value:string):string{return value;}export {F};`, "api.kirsrc": `import {F} from "./core.kirsrc";export {F as Apply};export default F;`, "main.kirsrc": `import F,{Apply} from "./api.kirsrc";function result():int64{const n:(x:int64)=>int64=F;const s:(x:string)=>string=Apply;return n(1)+len(s("a\0🐱"));}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range moduleOverloadBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testModuleOverloadRejections(t *testing.T) {
	for i, c := range moduleOverloadCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid source overload accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid source overload rejected", i, err, diag)
		}
	}
	dir := writeSourceModules(t, moduleOverloadFiles(true))
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Library: "only_overloads"}, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "at least one export") {
		t.Fatal("source overload silently created native wrappers", err)
	}
	if out, _, err := invoke(t, buildFrontend(t), `export function F(x:int64):int64{return x;}function F(x:boolean):int64{return 0;}function result():int64{return F(1);}`); err == nil || len(out) != 0 {
		t.Fatal("stdin overload publication bypassed native boundary")
	}
}

func testModuleOverloadCompilerMemory(t *testing.T) {
	inputs := moduleOverloadCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d overload module compiler inputs: 5 valid graphs and %d rejected scope/signature/selection/publication cases", len(inputs), len(inputs)-5)
}
