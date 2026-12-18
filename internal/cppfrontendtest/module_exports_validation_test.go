package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func moduleExportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`import {Secret} from "./config.kirsrc";function result():int64{return 0;}`,
		`import {Width as N,Width as N} from "./config.kirsrc";function result():int64{return 0;}`,
		`import {Width} from "./config.kirsrc";const Width:int64=1;function result():int64{return 0;}`,
		`import {Width} from "./config.kirsrc";function Width():int64{return 1;}function result():int64{return 0;}`,
		`import {Width} from "./config.kirsrc";type Width=int64;function result():int64{return 0;}`,
		`import {Width} from "./config.kirsrc";function result():int64{Width=8;return Width;}`,
		`import {Bytes} from "./config.kirsrc";function result():int64{Bytes[0]=uint8(1);return 0;}`,
		`import {Row} from "./config.kirsrc";function result():int64{Row.code=int16(1);return 0;}`,
		`import {Width} from "./config.kirsrc";function result():int64{return Width();}`,
		`import {Enabled} from "./config.kirsrc";type Bad=[Enabled]int64;function result():int64{return 0;}`,
		`import {Offset} from "./config.kirsrc";export const N:int64=Offset();function result():int64{return N;}`,
		`import {Offset as len} from "./config.kirsrc";const N:int64=len("abc");function result():int64{return N;}`,
		`export c const Value:int64=1;function result():int64{return Value;}`,
		`export const Value=1;function result():int64{return 0;}`,
		`export const Value:int8=128;function result():int64{return 0;}`,
		`export const A:int64=B;export const B:int64=A;function result():int64{return 0;}`,
	} {
		cases = append(cases, map[string]string{"config.kirsrc": moduleExportFiles()["config.kirsrc"], "main.kirsrc": source})
	}
	cases = append(cases,
		map[string]string{"main.kirsrc": `import {N} from "./dep.kirsrc";const Private:int64=1;function result():int64{return N;}`, "dep.kirsrc": `export const N:int64=Private;`},
		map[string]string{"main.kirsrc": `import {N} from "./dep.kirsrc";export const M:int64=N;function result():int64{return M;}`, "dep.kirsrc": `import {M} from "./main.kirsrc";export const N:int64=M;`},
		map[string]string{"main.kirsrc": `import {N} from "./dep.kirsrc";function result():int64{return N;}`, "dep.kirsrc": `export const N:int64=1;export function N():int64{return 2;}`},
	)
	return cases
}

func moduleExportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := writeSourceModules(t, moduleExportFiles())
	cases := []standardTextCompilerInput{{filepath.Join(valid, "main.kirsrc"), false}}
	for _, files := range moduleExportBadFiles() {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testModuleExportRejections(t *testing.T) {
	for i, c := range moduleExportCompilerInputs(t) {
		if !c.reject {
			continue
		}
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid exported constant accepted", i, err)
		}
	}
	for _, source := range []string{`export const N:int64=1;function result():int64{return N;}`, `export c const N:int64=1;function result():int64{return N;}`} {
		if out, _, err := invoke(t, buildFrontend(t), source); err == nil || len(out) != 0 {
			t.Fatal("raw/native constant export silently admitted")
		}
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `export const N:int64=1;`})
	if out, _, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.kirsrc"), "--library"); err == nil || len(out) != 0 {
		t.Fatal("source constants manufactured a native library API")
	}
}

func testModuleExportCompilerMemory(t *testing.T) {
	cases := moduleExportCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d source-module compiler inputs: exported constants and invalid visibility/type/dependency/const-write cases", len(cases))
}
