package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func namespaceDeclarationRejectedSources() []string {
	return append([]string{
		`namespace N{function f():int64{return 1;}}function result():int64{return f();}`,
		`namespace N{function f():int64{return 1;}}function result():int64{return N.missing();}`,
		`namespace N{function f():int64{return 1;}}function N():int64{return 2;}function result():int64{return 42;}`,
		`namespace N{function f():int64{return 1;}}type N=int64;function result():int64{return 42;}`,
		`namespace N{function f():int64{return 1;}}function f(N:int64):int64{return N;}function result():int64{return 42;}`,
		`namespace N{function f():int64{return 1;}}function result():int64{const N=3;return N;}`,
		`namespace N{function f():int64{return 1;}}function result():int64{type N=int64;return 42;}`,
		`namespace N{namespace {function f():int64{return 1;}}}function result():int64{return 42;}`,
		`namespace N{const value=1;}function result():int64{return 42;}`,
		`namespace N{let value:int64=1;}function result():int64{return 42;}`,
		`namespace N{class Value{x:int64;}}function result():int64{return 42;}`,
		`export namespace N{function f():int64{return 1;}}function result():int64{return 42;}`,
		`namespace N{export function f():int64{return 1;}}function result():int64{return 42;}`,
		`namespace N{function f(this:int64):int64{return this;}}function result():int64{return 42;}`,
		`namespace N{function f():int64{return 1;}}namespace N{function f():int64{return 2;}}function result():int64{return N.f();}`,
		`namespace N{function f<T>(x:T):T{return x;}}function result():int64{const f:(value:int64)=>int64=N.f<int64,uint64>;return f(42);}`,
		`namespace N{function f():int64{return 1;}}function result():int64{const value=N;return 42;}`,
		`namespace N{function f():int64{return 1;}}function result():int64{return N["f"]();}`,
		`namespace N{function f():int64{return 1;}`,
		`namespace N{function len(x:string):int64{return 2;}function f(x:[len("abc")]int64):int64{return x[0];}}function result():int64{return 42;}`,
		`const Width:int64=2;namespace N{function Width():int64{return 3;}function f(x:[Width]int64):int64{return x[0];}}function result():int64{return 42;}`,
		`type Width=int64;namespace N{function Width(x:int64):int64{return x+1;}function f(x:[Width(2)]int64):int64{return x[0];}}function result():int64{return 42;}`,
	},
		"namespace "+strings.Repeat("N", 257)+"{function f():int64{return 1;}}function result():int64{return 42;}",
		"namespace N{function "+strings.Repeat("f", 257)+"():int64{return 1;}}function result():int64{return 42;}",
	)
}
func TestCPPFrontendNamespaceRejections(t *testing.T) {
	for _, s := range namespaceDeclarationRejectedSources() {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil); err == nil || len(out) != 0 {
			t.Fatal("invalid namespace accepted", s)
		}
	}
	files := map[string]string{"dep.kirsrc": `export function Run():int64{return 42;}`, "main.kirsrc": `import * as N from "./dep.kirsrc";namespace N{function f():int64{return 1;}}function result():int64{return N.Run();}`}
	root := writeSourceModules(t, files)
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil); err == nil || len(out) != 0 {
		t.Fatal("namespace import collision accepted")
	}
}
func TestCPPFrontendNamespaceCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	sources := append([]string{namespaceDeclarationsSource, `namespace N{function f():int64{return 42;}}function result():int64{return N.f();}`}, namespaceDeclarationRejectedSources()...)
	for i, s := range sources {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= 2})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler module graphs: accepted namespace lowering and ordinary status-1 rejections match byte-for-byte under instrumented compiler and full Valgrind", len(cases))
}
