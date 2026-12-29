package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func savedRestFunctionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	base := `function F(...xs:Array<int64>):Array<int64>{return xs;}`
	for _, body := range []string{
		`const f=F;return len(f());`,
		`const f=F;const g=f;return len(g(1,...[2,3],...[]));`,
		`const f=F;return len((f)(1,2));`,
		`const f=F;f?.();f?.(1,...[2]);return 0;`,
		`const f=F;const run=():int64=>{const g=f;g?.(1);return len(g(...[2,3]));};return run();`,
		`const f=F;{const F=0;return len(f(1));}`,
		`const f=(F);return len(f(1));`,
		`const f=F;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,(items:Array<int64>):Array<int64>=>f(...items));return len(r);`,
		`const f=F;return len(f(` + strings.TrimSuffix(strings.Repeat("1,", 64), ",") + `));`,
	} {
		add(map[string]string{"main.kirsrc": base + `function result():int64{` + body + `}`}, false)
	}
	for _, source := range []string{
		`function F(v:int64=42,...xs:Array<int64>):int64{return v+len(xs);}function result():int64{const f=F;const g=f;g?.();return (g)();}`,
		`function F<T=string>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const f=F;f?.("x");return len(f());}`,
		`function F<T>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const f=F<int64>;return len(f(42));}`,
		`function F<U extends integer,T=string>(...xs:Array<T>):Array<T>{const width=sizeOf<U>();return xs;}function result():int64{const f=F<uint16>;return len(f("x"));}`,
		`class A{static F<T=string>(...xs:Array<T>):Array<T>{return xs;}}function result():int64{type B=A;const f=B["F"];const g=f;g?.("x");return len((g)());}`,
		`class A{static F(v:int64=42,...xs:Array<int64>):int64{return v+len(xs);}}function result():int64{const f=A.F;const g=():int64=>f();return g();}`,
		`function Plain(xs:Array<int64>):int64{return len(xs);}class A{static get F():(xs:Array<int64>)=>int64{return Plain;}}function result():int64{const f=A.F;const xs:Array<int64>=[1];return f(xs);}`,
		`function Plain(xs:Array<int64>):int64{return len(xs);}function Apply(f:(xs:Array<int64>)=>int64):int64{const xs:Array<int64>=[1];return f(xs);}function result():int64{return Apply(Plain);}`,
		`function F(xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{const f:(xs:Array<int64>)=>int64=F;const xs:Array<int64>=[1];return f(xs);}`,
	} {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	core := `export function F<T=string>(...xs:Array<T>):Array<T>{return xs;}export default F;`
	for _, body := range []string{
		`import D,{F as Named} from "./core.kirsrc";function result():int64{const a=D<int64>;const b=Named<int64>;return len(a(1))+len(b(2));}`,
		`import * as API from "./core.kirsrc";function result():int64{const f=API.F<int64>;const g=API.default;g?.("x");return len(f(1));}`,
	} {
		add(map[string]string{"core.kirsrc": core, "main.kirsrc": body}, false)
	}
	add(map[string]string{"core.kirsrc": core, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";export {default} from "./core.kirsrc";`, "main.kirsrc": `import D,{F as G} from "./api.kirsrc";function result():int64{const f=D<int64>;const g=G<int64>;g?.(1);return len(f(...[2,3]));}`}, false)
	for _, body := range []string{
		`const f:(xs:Array<int64>)=>Array<int64>=F;return 0;`,
		`const f=F;const g:(xs:Array<int64>)=>Array<int64>=f;return 0;`,
		`let f=F;return 0;`,
		`const f=F;let g=f;return 0;`,
		`const f=F;const xs=[f];return 0;`,
		`const f=F;const r={f:f};return 0;`,
		`const f=F;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,f);return len(r);`,
		`const f=F;const g=f;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,g);return len(r);`,
		`const f=F;return len(f(true));`,
		`const f=F;const flags:boolean[1]=[true];return len(f(...flags));`,
		`const f=F;return len(f([1]));`,
		`const f=F;return len(f<int64>());`,
		`const f=F;f<int64>?.();return 0;`,
		`const f=F;return f?.();`,
		`const f=F;const F=1;return 0;`,
		`const g=f;const f=F;return 0;`,
		`const f=F;f=null;return 0;`,
		`const f=F;return len(f(` + strings.TrimSuffix(strings.Repeat("1,", 65), ",") + `));`,
	} {
		add(map[string]string{"main.kirsrc": base + `function result():int64{` + body + `}`}, true)
	}
	for _, source := range []string{
		`function F(v:int64,...xs:Array<int64>):int64{return v;}function result():int64{const f=F;return f();}`,
		`function F(v:int64,...xs:Array<int64>):int64{return v;}function result():int64{const f=F;const xs:Array<int64>=[1];return f(...xs);}`,
		`function F<T>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const f=F;return 0;}`,
		`function F<T extends integer>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const f=F<string>;return 0;}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(v:boolean):int64{return 0;}function result():int64{const f=F;return 0;}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function Apply(f:(xs:Array<int64>)=>int64):int64{return 0;}function result():int64{const f=F;return Apply(f);}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function Make():(xs:Array<int64>)=>int64{const f=F;return f;}function result():int64{return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{const A=1;const f=A.F;return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{type B=A;const B=1;const f=B["F"];return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{const f:(xs:Array<int64>)=>void=A.F;return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	return inputs
}

func testSavedRestFunctionInputs(t *testing.T) {
	inputs := savedRestFunctionCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp", CPPBindings: writeOutCatalog(t, optionalKnownBindings())}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid saved rest function accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid saved rest function rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	files := map[string]string{"main.kirsrc": `function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{const f=F;return f();}`}
	dir := writeSourceModules(t, files)
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil)
	if err == nil || len(out) != 0 {
		t.Fatal("saved allocating rest callable escaped freestanding profile")
	}
}
