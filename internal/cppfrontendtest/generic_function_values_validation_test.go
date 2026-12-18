package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func genericFunctionValueCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{genericFunctionValueFiles(),
		{"main.kirsrc": `function Copy<T>(value:T):T{return value;}function result():int64{const f=Copy<int64>
return (f)(42)}`},
		{"main.kirsrc": `function Copy<T>(value:T):T{return value;}function result():int64{const f:(value:int64)=>int64=Copy;return f(42);}`},
		{"main.kirsrc": `function Empty<T>():Array<T>{return [];}function result():int64{const f:()=>Array<string>=Empty;return len(f());}`},
		{"main.kirsrc": `function First<T,U>(a:T,tag:U):T{return a;}function result():int64{const f=First<int64,boolean>;return f(42,true);}`},
		{"main.kirsrc": `function Copy<T>(value:T):T{return value;}function result():int64{const f=Copy<int64>;const a=1;const b=2;if(a<b){return f(42);}return 0;}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, body := range genericFunctionValueBadSources() {
		dir := writeSourceModules(t, map[string]string{"values.kirsrc": genericFunctionValueHelpers, "main.kirsrc": `import * as API from "./values.kirsrc";function result():int64{` + body + `}`})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	for _, source := range []string{
		`function Copy<T>(value:T):T{return value;}function Bad<U>(value:U):U{const f=Copy<U>;return f(value);}function result():int64{return 0;}`,
		`function Rest<T>(...values:Array<T>):Array<T>{return values;}function result():int64{const f:(values:Array<int64>)=>Array<int64>=Rest<int64>;return 0;}`,
		`function Copy<T,U>(value:T):T{return value;}function result():int64{const f:(value:int64)=>int64=Copy;return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testGenericFunctionValueRejections(t *testing.T) {
	for i, c := range genericFunctionValueCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid generic function value accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic function value rejected", i, err, diag)
		}
	}
	for _, source := range []string{
		`function Copy<T>(value:T):T{return value;}function result():int64{const f=Copy<Box<int64>>;return 0;}`,
		`function Copy<T>(value:T):T{return value;}function result():int64{const f=Copy<Channel<int64>>;return 0;}`,
		`function Only<T>():int64{return 1;}function result():int64{const f=Only<Box<int64>>;return 0;}`,
	} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("resource-bearing generic function reference accepted", err)
		}
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `function Copy<T>(value:T):T{return value;}function result():int64{const f=Copy<int64>;return f(42);}`})
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil); err == nil || len(out) != 0 {
		t.Fatal("unresolved generic reference escaped freestanding profile", err)
	}
}

func testGenericFunctionValueCompilerMemory(t *testing.T) {
	inputs := genericFunctionValueCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d generic-function-value compiler inputs: 6 valid graphs and %d rejected arity/type/context/constraint/scope cases", len(inputs), len(inputs)-6)
}
