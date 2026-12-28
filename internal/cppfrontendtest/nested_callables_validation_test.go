package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendNestedCallablesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(v:int64)=>int64;function Apply(f:Callback):int64{return f(1);}function Add(this:int64,v:int64=1):int64{return this+v;}`
	for _, test := range []struct{ name, body, diagnostic string }{
		{"before initialization", `const g=():int64=>f(1);const f=int64(1).Add;return g();`, "initialized const"},
		{"self capture", `const n=1;const f=(v:int64):int64=>f(v)+n;return f(1);`, "initialized const"},
		{"mutual capture", `const n=1;const f=(v:int64):int64=>g(v)+n;const g=(v:int64):int64=>f(v);return f(1);`, "initialized const"},
		{"mutable value", `let n=1;const f=int64(1).Add;const g=():int64=>f(n);return g();`, "initialized const"},
		{"mutate captured callable", `const f=int64(1).Add;const g=():int64=>{f=null;return 0;};return g();`, "assignment to const"},
		{"mutate saved value", `const n=1;const f=int64(1).Add;const g=():int64=>{n=2;return f(n);};return g();`, "assignment to const"},
		{"let composed binding", `const f=int64(1).Add;let g=(v:int64):int64=>f(v);return g(1);`, "local arrow capture"},
		{"general callback escape", `const f=int64(1).Add;const g=(v:int64):int64=>f(v);return Apply(g);`, "may only be directly invoked"},
		{"array escape", `const f=int64(1).Add;const g=(v:int64):int64=>f(v);const values=[g];return 0;`, "may only be directly invoked"},
		{"record escape", `const f=int64(1).Add;const g=(v:int64):int64=>f(v);const row={g:g};return 0;`, "may only be directly invoked"},
		{"return captured binding inside composition", `const f=int64(1).Add;const g=():Callback=>f;return 0;`, "may only be directly invoked"},
		{"argument type", `const f=int64(1).Add;const g=():int64=>f("bad");return g();`, "argument type mismatch"},
		{"argument count", `const f=int64(1).Add;const g=():int64=>f(1,2);return g();`, "argument count mismatch"},
		{"method name shadow", `const n:int64=1;const f=int64(1).Add;let Add=2;const g=():int64=>n.Add()+f();return g();`, "name is shadowed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, d, e := invoke(t, frontend, prefix+`function result():int64{`+test.body+`}`)
			if e == nil || len(out) != 0 || !strings.Contains(d, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, e, d)
			}
		})
	}
	source := prefix + `function Factory():Callback{const f=int64(1).Add;const g=(v:int64):int64=>f(v);return g;}function result():int64{return 0;}`
	if out, d, e := invoke(t, frontend, source); e == nil || len(out) != 0 || !strings.Contains(d, "may only be directly invoked") {
		t.Fatalf("composed callable escaped: %v %s", e, d)
	}
}

func captureCapacitySource(count int) string {
	var source strings.Builder
	source.WriteString(`function result():int64{`)
	for i := 0; i < count; i++ {
		fmt.Fprintf(&source, `const value%d=%d;`, i, i)
	}
	source.WriteString(`const f=():int64=>`)
	for i := 0; i < count; i++ {
		if i != 0 {
			source.WriteString("+")
		}
		fmt.Fprintf(&source, "value%d", i)
	}
	source.WriteString(`;const g=():int64=>f();return g();}`)
	return source.String()
}
func TestCPPFrontendNestedCallableCapacity(t *testing.T) {
	frontend := buildFrontend(t)
	if out, d, e := invoke(t, frontend, captureCapacitySource(64)); e != nil || len(out) == 0 {
		t.Fatalf("64-value environment rejected: %v %s", e, d)
	}
	if out, d, e := invoke(t, frontend, captureCapacitySource(65)); e == nil || len(out) != 0 || !strings.Contains(d, "exceeds 64 value parameters") {
		t.Fatalf("oversized environment accepted: %v %s", e, d)
	}
}
func TestCPPFrontendNestedCallablesTraps(t *testing.T) {
	for _, body := range []string{
		`const n=1;const f=(v:int64=1/0):int64=>n+v;const g=():int64=>f();return g();`,
		`const values=[1];const f=(i:int64):int64=>values[i];const g=(i:int64):int64=>f(i);return g(1);`,
		`const f=int64(1).Add;const g=(v:int64):int64=>f(v);return g(1/0);`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Add(this:int64,v:int64):int64{return this+v;}function result():int64{`+body+`}`)
		})
	}
}
func TestCPPFrontendNestedCallablesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: nestedCallableSource},
		{source: nestedCallableDiamondSource(24)},
		{source: captureCapacitySource(65), reject: true},
		{source: `function Add(this:int64,v:int64):int64{return this+v;}function result():int64{const f=int64(1).Add;const g=():int64=>f("bad");return g();}`, reject: true},
	})
}
