package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func scopedNamespaceAliasRejectedSources() []string {
	cases := []string{
		`namespace App{namespace Local=Unknown;}`,
		`namespace App{namespace A=B;namespace B=A;}`,
		`namespace App{namespace A=A;}`,
		`namespace App{namespace A=Target;namespace A=Target;}namespace Target{}`,
		`namespace App{namespace A=Target;namespace A{}}namespace Target{}`,
		`namespace App{namespace A=Target;type A=int64;}namespace Target{}`,
		`namespace App{namespace A=Target;const A:int64=1;}namespace Target{}`,
		`namespace App{namespace A=Target;function A():int64{return 1;}}namespace Target{}`,
		`namespace App{namespace A=Target;namespace A.Child{}}namespace Target{}`,
		`namespace App{namespace A=App;}`,
		`namespace App{namespace A=Other;}namespace Other{namespace B=App;}`,
		`namespace Target{const Value:int64=42;}namespace App{namespace A=Target.Value;}`,
		`namespace Target{function value():int64{return 42;}}namespace App{namespace A=Target.value;}`,
		`namespace Target{type Word=int64;}namespace App{namespace A=Target.Word;}`,
		`namespace Target{const Value:int64=42;}namespace App{const Target:int64=1;namespace A=Target;}`,
		`namespace Target{const Value:int64=42;}namespace App{type Target=int64;namespace A=Target;}`,
		`namespace Target{const Value:int64=42;}namespace App{function Target():int64{return 42;}namespace A=Target;}`,
		`namespace App{namespace A=Target;}namespace Target{}function f():int64{return A.Value;}`,
		`namespace App{namespace A=Target;function f(A:int64):int64{return A;}}namespace Target{}`,
		`namespace App{namespace A=Target;function f():int64{const A=1;return A;}}namespace Target{}`,
		`namespace App{namespace A=Target;function f():int64{return A.missing();}}namespace Target{}`,
		`namespace App{export namespace A=Target;}namespace Target{}`,
		`namespace App{namespace A=;}`,
		`namespace App{namespace A=Target.;}namespace Target{}`,
		`namespace App{namespace A=Target namespace Child{}}namespace Target{}`,
	}
	var many strings.Builder
	many.WriteString(`namespace Root=App;namespace App{`)
	for i := 0; i < 64; i++ {
		fmt.Fprintf(&many, "namespace A%d=Target;", i)
	}
	many.WriteString(`}namespace Target{}`)
	return append(cases, many.String())
}

func scopedNamespaceAliasRejectedFiles() []map[string]string {
	var graphs []map[string]string
	for _, source := range scopedNamespaceAliasRejectedSources() {
		graphs = append(graphs, map[string]string{"main.kirsrc": source + `function result():int64{return 42;}`})
	}
	for _, source := range []string{
		`import type * as Package from "./dep.kirsrc";namespace App{namespace Local=Package;function run():int64{return Local.Value;}}`,
		`import * as Package from "./dep.kirsrc";namespace App{namespace Local=Package;function run():int64{return Local.Secret;}}`,
		`import * as Package from "./dep.kirsrc";namespace App{namespace Local=Package.Value;}`,
	} {
		graphs = append(graphs, map[string]string{"dep.kirsrc": `export type Word=int64;export const Value:Word=42;const Secret:Word=99;`, "main.kirsrc": source + `function result():int64{return 42;}`})
	}
	return graphs
}

func TestCPPFrontendScopedNamespaceAliasRejections(t *testing.T) {
	for _, files := range scopedNamespaceAliasRejectedFiles() {
		root := writeSourceModules(t, files)
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid scoped alias accepted", files["main.kirsrc"])
		}
	}
}

func TestCPPFrontendScopedNamespaceAliasCompilerMemory(t *testing.T) {
	graphs := append([]map[string]string{{"main.kirsrc": scopedNamespaceAliasSource}}, scopedNamespaceAliasCompositions()...)
	valid := len(graphs)
	graphs = append(graphs, scopedNamespaceAliasRejectedFiles()...)
	var inputs []standardTextCompilerInput
	for i, files := range graphs {
		root := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= valid})
	}
	checkFrontendModuleMemoryCases(t, inputs)
	t.Logf("%d accepted / %d rejected module graphs preserve ordinary output/diagnostics under ASan/UBSan and Valgrind", valid, len(graphs)-valid)
}
