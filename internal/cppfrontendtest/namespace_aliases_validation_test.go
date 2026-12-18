package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func namespaceAliasRejectedFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`namespace Alias=Unknown;`,
		`namespace Alias=N.f;namespace N{function f():int64{return 42;}}`,
		`namespace A=B;namespace B=A;`,
		`namespace A=A;`,
		`namespace A=B.Child;namespace B=A.Other;`,
		`namespace Alias=N;namespace Alias=N;namespace N{}`,
		`namespace N=N;namespace N{}`,
		`namespace Alias=N;namespace N{}namespace Alias.Child{}`,
		`namespace Alias=N;namespace N{}function Alias():int64{return 42;}`,
		`namespace Alias=N;namespace N{}type Alias=int64;`,
		`namespace Alias=N;namespace N{}const Alias:int64=42;`,
		`namespace Alias=N;namespace N{}function f(Alias:int64):int64{return Alias;}`,
		`namespace Alias=N;namespace N{}function f():int64{const Alias=42;return Alias;}`,
		`namespace Alias=N;namespace N{}function f<Alias>(value:Alias):Alias{return value;}`,
		`namespace Alias=N;namespace N{}function f():int64{const value=Alias;return 42;}`,
		`namespace Alias=N;namespace N{function value():int64{return 42;}}function f():int64{return Alias["value"]();}`,
		`namespace N{namespace Alias=N;}`,
		`export namespace Alias=N;namespace N{}`,
		`namespace Alias=;`,
		`namespace Alias=N.;namespace N{}`,
		`namespace Alias=N namespace N{}`,
		`namespace Alias=Nope.Child;`,
		`namespace Alias=N;namespace N{}function f():int64{return Alias.missing();}`,
		`namespace ` + strings.Repeat("A", 257) + `=N;namespace N{}`,
		`namespace Alias=` + strings.Repeat("N.", 32) + `Last;`,
		`namespace Alias=` + strings.Repeat("N", 128) + `.` + strings.Repeat("M", 128) + `;`,
	} {
		cases = append(cases, map[string]string{"main.kirsrc": source + `function result():int64{return 42;}`})
	}
	for _, source := range []string{
		`import * as Values from "./values.kirsrc";namespace Values=Values;`,
		`import {Count} from "./values.kirsrc";namespace Count=Values;`,
		`import * as Values from "./values.kirsrc";namespace Alias=Values.Count;`,
		`import * as Values from "./values.kirsrc";namespace Alias=Values.Bias;`,
		`import type * as Values from "./values.kirsrc";namespace Alias=Values;function f():int64{return Alias.run();}`,
		`import * as Values from "./values.kirsrc";namespace Alias=Values;function f():int64{return Alias.Secret;}`,
	} {
		cases = append(cases, map[string]string{"values.kirsrc": `export type Count=int64;export const Bias:int64=31;const Secret:int64=42;export function run():int64{return 42;}`, "main.kirsrc": source + `function result():int64{return 42;}`})
	}
	var declarations strings.Builder
	for i := 0; i < 65; i++ {
		fmt.Fprintf(&declarations, "namespace A%d=N;", i)
	}
	declarations.WriteString(`namespace N{}function result():int64{return 42;}`)
	return append(cases, map[string]string{"main.kirsrc": declarations.String()})
}

func TestCPPFrontendNamespaceAliasRejections(t *testing.T) {
	for _, files := range namespaceAliasRejectedFiles() {
		root := writeSourceModules(t, files)
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid namespace alias accepted", files["main.kirsrc"])
		}
	}
}

func TestCPPFrontendNamespaceAliasCompilerMemory(t *testing.T) {
	graphs := append([]map[string]string{namespaceAliasFiles(), {"main.kirsrc": `namespace Alias=N;namespace N{function f():int64{return 42;}}function result():int64{return Alias.f();}`}}, namespaceAliasRejectedFiles()...)
	var inputs []standardTextCompilerInput
	for i, files := range graphs {
		root := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= 2})
	}
	checkFrontendModuleMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected module graphs preserve ordinary compiler output/diagnostics under ASan/UBSan and Valgrind", len(inputs))
}
