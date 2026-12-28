package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendBoundMethodsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(v:int64)=>int64;function Add(this:int64,v:int64=1):int64{return this+v;}function Plain(v:int64):int64{return v;}function Apply(f:Callback):int64{return f(1);}`
	for _, test := range []struct{ name, body, diagnostic string }{
		{"missing method", `const f=1.Missing;return 0;`, "unknown value method"},
		{"ordinary function", `const f=1.Plain;return 0;`, "unknown value method"},
		{"receiver mismatch", `const f=true.Add;return 0;`, "receiver type mismatch"},
		{"annotation receiver included", `const f:(r:int64,v:int64)=>int64=int64(1).Add;return 0;`, "annotation mismatch"},
		{"annotation result", `const f:(v:int64)=>boolean=int64(1).Add;return 0;`, "annotation mismatch"},
		{"alias annotation", `const f=int64(1).Add;const copy:()=>int64=f;return 0;`, "annotation mismatch"},
		{"let binding", `let f=int64(1).Add;return f(1);`, "field access requires a record"},
		{"let alias", `const f=int64(1).Add;let copy=f;return copy(1);`, "may only be directly invoked"},
		{"callback escape", `const f=int64(1).Add;return Apply(f);`, "may only be directly invoked"},
		{"array escape", `const f=int64(1).Add;const values=[f];return 0;`, "may only be directly invoked"},
		{"record escape", `const f=int64(1).Add;const row={f:f};return 0;`, "may only be directly invoked"},
		{"receiver before initialization", `const f=value.Add;const value=1;return 0;`, "before initialization"},
		{"alias before initialization", `const copy=f;const f=int64(1).Add;return 0;`, "before initialization"},
		{"name shadow", `const Add=1;const f=int64(1).Add;return 0;`, "name is shadowed"},
		{"nested name shadow", `let Add=1;const g=():int64=>{const f=int64(1).Add;return f();};return g();`, "name is shadowed"},
		{"call argument type", `const f=int64(1).Add;return f("text");`, "argument type mismatch"},
		{"call argument count", `const f=int64(1).Add;return f(1,2);`, "argument count mismatch"},
		{"alias mutation", `const f=int64(1).Add;const copy=f;copy=null;return 0;`, "assignment to const"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+test.body+`}`)
			if err == nil || len(out) != 0 || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, err, diagnostic)
			}
		})
	}
	for _, source := range []string{
		prefix + `function Factory():Callback{const f=int64(1).Add;return f;}function result():int64{return 0;}`,
		prefix + `function result():int64{const f=int64(1).Add;const alias=f;return Apply(alias);}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "may only be directly invoked") {
			t.Fatalf("bound callable escaped: %v %s", err, diagnostic)
		}
	}
}

func TestCPPFrontendBoundMethodsTraps(t *testing.T) {
	for _, body := range []string{
		`const values:int64[1]=[1];let index=1;const f=values[index].Add;return 0;`,
		`const f=(int64(1)/0).Add;return 0;`,
		`const f=int64(1).Add;return f(1/0);`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Add(this:int64,v:int64=1):int64{return this+v;}function result():int64{`+body+`}`)
		})
	}
}

func TestCPPFrontendBoundMethodsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: boundMethodSource},
		{source: `function Add(this:int64,v:int64):int64{return this+v;}function result():int64{const f=int64(1).Add;return f("text");}`, reject: true},
		{source: `function Add(this:int64):int64{return this;}function result():int64{const f=value.Add;const value=1;return 0;}`, reject: true},
	})
}
