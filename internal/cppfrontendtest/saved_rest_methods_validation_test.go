package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func savedRestMethodCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	base := `export function F<T>(this:T,...xs:Array<T>):Array<T>{return [this,...xs];}`
	valid := []string{
		`const n:int64=42;const f=n.F;return len(f());`,
		`const n:int64=42;const f=n.F;const g=f;return len(g(1,...[2,3]));`,
		`const n:int64=42;const f=n.F<int64>;return len((f)(1,...[2]));`,
		`const n:int64=42;const f=n.F;f?.(1,...[2]);return 0;`,
		`const n:int64=42;const f=n.F;const g=f;const run=():int64=>{const h=g;h?.(...[1]);return len(h(2));};return run();`,
		`const n:int64=42;const f=n.F;{const F=0;return len(f(1));}`,
		`const f="owned-string-with-nul\0tail".F;return len(f("tail"));`,
		`const n:int64=42;const f=n.F;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,(items:Array<int64>):Array<int64>=>f(...items));return len(r);`,
	}
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	for _, body := range valid {
		add(map[string]string{"core.kirsrc": base, "api.kirsrc": `export {F} from "./core.kirsrc";`, "main.kirsrc": `import {F} from "./api.kirsrc";function result():int64{` + body + `}`}, false)
	}
	for _, source := range []string{
		`class A{base:int64;F(v:int64=this.base,...xs:Array<int64>):int64{return v+len(xs);}}function result():int64{let a=new A(42);const f=a.F;a.base=9;f?.();return (f)();}`,
		`class A{F<T=string>(...xs:Array<T>):Array<T>{return xs;}}function result():int64{const f=new A().F;f?.("x");return len(f());}`,
		`function F<T>(this:Array<T>,...xs:Array<T>):Array<T>{return concat(this,xs);}function result():int64{const a:Array<int64>=[1];const f=a.F;return len(f(2,...a));}`,
		`function F(this:int32,...xs:Array<int64>):int64{return len(xs);}function result():int64{const f=1.F;return f(` + strings.TrimSuffix(strings.Repeat("1,", 64), ",") + `);}`,
		`class A{F(xs:Array<int64>):int64{return len(xs);}F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const f:(xs:Array<int64>)=>int64=new A().F;const xs:Array<int64>=[1];return f(xs);}`,
		`function Id(n:int64):int64{return n;}function F(this:int64,...xs:Array<int64>):int64{return len(xs);}function result():int64{const r={F:Id};const f=r.F;return f(42);}`,
	} {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, body := range []string{
		`const n:int64=1;const f:(xs:Array<int64>)=>Array<int64>=n.F;return 0;`,
		`const n:int64=1;const f=n.F;const g:(xs:Array<int64>)=>Array<int64>=f;return 0;`,
		`const n:int64=1;let f=n.F;return 0;`,
		`const n:int64=1;const f=n.F;let g=f;return 0;`,
		`const n:int64=1;const f=n.F;const xs=[f];return 0;`,
		`const n:int64=1;const f=n.F;const r={f:f};return 0;`,
		`const n:int64=1;const f=n.F;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,f);return len(r);`,
		`const n:int64=1;const f=n.F;const g=f;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,g);return len(r);`,
		`const n:int64=1;const f=n.F;const xs:Array<Array<int64>>=[[1,2]];const r=map(xs,(f));return len(r);`,
		`const n:int64=1;const f=n.F;return len(f(true));`,
		`const n:int64=1;const f=n.F;const flags:boolean[1]=[true];return len(f(...flags));`,
		`const n:int64=1;const f=n.F;return len(f([1]));`,
		`const n:int64=1;const f=n.F;return len(f<int64>());`,
		`const n:int64=1;const f=n.F;f?.<int64>();return 0;`,
		`const n:int64=1;const f=n.F;return f?.();`,
		`const f=n.F;const n:int64=1;return 0;`,
		`const g=f;const n:int64=1;const f=n.F;return 0;`,
		`const n:int64=1;const F=0;const f=n.F;return 0;`,
		`const n:int64=1;const f=n.F;f=null;return 0;`,
		`const n:int64=1;const f=n.F;return len(f(` + strings.TrimSuffix(strings.Repeat("1,", 65), ",") + `));`,
	} {
		add(map[string]string{"core.kirsrc": base, "main.kirsrc": `import {F} from "./core.kirsrc";function result():int64{` + body + `}`}, true)
	}
	for _, source := range []string{
		`function F(this:int64,v:int64,...xs:Array<int64>):int64{return v;}function result():int64{const f=1.F;return f();}`,
		`function F(this:int64,v:int64,...xs:Array<int64>):int64{return v;}function result():int64{const f=1.F;const xs:Array<int64>=[1];return f(...xs);}`,
		`function F<T extends integer>(this:T,...xs:Array<T>):T{return this;}function result():int64{const f="x".F;return 0;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return len(xs);}function F(this:int64,v:boolean):int64{return 0;}function result():int64{const f=1.F;return 0;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return len(xs);}function Apply(f:(xs:Array<int64>)=>int64):int64{return 0;}function result():int64{const f=1.F;return Apply(f);}`,
		`function F(this:int64,...xs:Array<int64>):int64{return len(xs);}function Make():(xs:Array<int64>)=>int64{const f=1.F;return f;}function result():int64{return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	return inputs
}

func testSavedRestMethodInputs(t *testing.T) {
	inputs := savedRestMethodCompilerInputs(t)
	for i, c := range inputs {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid saved rest method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid saved rest method rejected", err)
			}
		})
	}
	t.Logf("%d saved rest-method graphs", len(inputs))
}
