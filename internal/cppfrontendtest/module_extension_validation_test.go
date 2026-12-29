package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strconv"
	"testing"
)

func moduleExtensionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	base := `export function F(this:int64,v:int64=7):int64{return this+v;}`
	graphs := []map[string]string{
		{"core.kirsrc": base, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n:int64=35;return n.F();}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=35;return n.G();}`},
		{"core.kirsrc": `function F<T>(this:T,v:T=this):T{return v;}export {F};export default F;`, "api.kirsrc": `export {default,F as G} from "./core.kirsrc";`, "main.kirsrc": `import Def,{G} from "./api.kirsrc";function result():int64{const n:int64=42;const f=n.Def;const g=f;g?.();return n.G<int64>();}`},
		{"core.kirsrc": `export function F<T>(this:Array<T>,...xs:Array<T>):Array<T>{return concat(this,xs);}`, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const xs:Array<int64>=[1];xs.G?.(2,...xs);return len(xs.G(...xs));}`},
		{"core.kirsrc": `function F(this:int64,v:int64=1):int64{return this+v;}function F(this:int64,v:boolean):int64{return this;}export {F};`, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=41;const f:(v:int64)=>int64=n.G;return f();}`},
		{"core.kirsrc": `export function F(this:int64,xs:Array<int64>):int64{return len(xs);}function F(this:int64,...xs:Array<int64>):int64{return len(xs);}`, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;const xs:Array<int64>=[1];return n.G(xs)+n.G(...xs);}`},
		{"core.kirsrc": `function F(this:int64):int64{return this;}export default F;`, "main.kirsrc": `import * as API from "./core.kirsrc";function result():int64{return API.default(42);}`},
		{"core.kirsrc": base, "api.kirsrc": `import {F as Local} from "./core.kirsrc";export {Local as Public};export default Local;`, "main.kirsrc": `import Def,{Public as G} from "./api.kirsrc";function result():int64{const n:int64=1;return n.Def()+n.G();}`},
		{"core.kirsrc": base, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": `import {F} from "./api.kirsrc";function result():int64{const n:int64=35;return n.F();}`},
		{"a.kirsrc": base, "b.kirsrc": base, "main.kirsrc": `import {F as A} from "./a.kirsrc";import {F as B} from "./b.kirsrc";function result():int64{const n:int64=1;return n.A()+n.B();}`},
		{"core.kirsrc": `function Hidden(this:int64):int64{return this+1;}export function Run(n:int64):int64{return n.Hidden();}`, "main.kirsrc": `import {Run} from "./core.kirsrc";function Hidden(this:int64):int64{return 99;}function result():int64{return Run(41);}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F} from "./core.kirsrc";function Id(v:int64):int64{return v;}function result():int64{const r:{F:(v:int64)=>int64}={F:Id};return r.F(42);}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F} from "./core.kirsrc";class A{get F():(v:int64)=>int64{return Id;}}function Id(v:int64):int64{return v;}function result():int64{const a=new A();return a.F(42);}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F} from "./core.kirsrc";class A{F(v:int64):int64{return v;}}function result():int64{return new A().F(42);}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=35;const f=n.G;{const G:int64=0;return f();}}`},
		{"main.kirsrc": `export function F(this:int64,v:int64=7):int64{return this+v;}function result():int64{const n:int64=35;return n.F();}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range graphs {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	bad := []map[string]string{
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;return n.F();}`},
		{"core.kirsrc": `function F(this:int64):int64{return this;}export function Run():int64{return 0;}`, "main.kirsrc": `import {Run} from "./core.kirsrc";function result():int64{const n:int64=1;return n.F();}`},
		{"core.kirsrc": base, "main.kirsrc": `import * as API from "./core.kirsrc";function result():int64{const n:int64=1;return n.F();}`},
		{"core.kirsrc": base, "main.kirsrc": `import type {F} from "./core.kirsrc";function result():int64{return 0;}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;const G:int64=0;return n.G();}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;const G:int64=0;const f=():int64=>n.G();return f();}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;const f=():int64=>{const G:int64=0;return n.G();};return f();}`},
		{"core.kirsrc": base, "main.kirsrc": `import {F as G} from "./core.kirsrc";function result():int64{const n:int64=1;return n.G("incompatible");}`},
		{"core.kirsrc": `export function F<T extends integer>(this:T):T{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n="x";n.F();return 0;}`},
		{"core.kirsrc": `export function F<T>(this:T):T{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n:int64=1;const v=n.F<string>();return len(v);}`},
		{"core.kirsrc": `export function F<T>(this:T):T{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n:int64=1;const f:()=>int8=n.F;return 0;}`},
		{"core.kirsrc": `export function F(this:int64,...xs:Array<int64>):void{}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n:int64=1;const f=n.F;const escape=[f];return 0;}`},
		{"core.kirsrc": `export function F(this:int64,...xs:Array<int64>):void{}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{const n:int64=1;return n.F?.(2);}`},
		{"core.kirsrc": `export function F<T>(this:T):T{return this;}function F(this:int64):int64{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{return 0;}`},
		{"core.kirsrc": `function F(this:int64):int64{return this;}function F(v:boolean):int64{return 0;}export {F};`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{return 0;}`},
		{"core.kirsrc": `export function F<T>(this:T):T{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";class A{F():int64{return 1;}}function result():int64{return new A().F();}`},
		{"core.kirsrc": `function F(this:int64):int64{return this;}export function Run():int64{return 0;}`, "api.kirsrc": `export {F} from "./core.kirsrc";`, "main.kirsrc": `import {F} from "./api.kirsrc";function result():int64{return 0;}`},
		{"a.kirsrc": base, "b.kirsrc": base, "api.kirsrc": `export * from "./a.kirsrc";export * from "./b.kirsrc";`, "main.kirsrc": `import {F} from "./api.kirsrc";function result():int64{return 0;}`},
		{"core.kirsrc": `export c function F(this:int64):int64{return this;}`, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{return 0;}`},
		{"core.kirsrc": `export class A{value:int64;}`, "main.kirsrc": `function result():int64{return 0;}import {A} from "./core.kirsrc";`},
	}
	for _, files := range bad {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testModuleExtensionInputs(t *testing.T) {
	for i, c := range moduleExtensionCompilerInputs(t) {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid module extension graph accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid module extension graph rejected", err)
			}
		})
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `export function F(this:int64):int64{return this;}`})
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Library: "extensions_only", Emit: "cpp"}, nil)
	if err == nil || len(out) != 0 {
		t.Fatal("source extension silently created a native API", err)
	}
}
