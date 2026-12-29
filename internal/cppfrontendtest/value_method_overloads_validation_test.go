package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendValueMethodOverloadRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, source, diagnostic string }{
		{"duplicate scalar", `function F(this:int64,x:int64):int64{return this;}function F(this:int64,y:int64):int64{return y;}`, "duplicate value method receiver"},
		{"transparent alias", `type A=int64;function F(this:A):int64{return this;}function F(this:int64):int64{return this;}`, "duplicate value method receiver"},
		{"structural aliases", `type A={x:int64,y:boolean};type B={y:boolean,x:int64};function F(this:A):int64{return this.x;}function F(this:B):int64{return this.x;}`, "duplicate value method receiver"},
		{"array alias", `type A=[2]int64;function F(this:A):int64{return this[0];}function F(this:[2]int64):int64{return this[1];}`, "duplicate value method receiver"},
		{"ordinary function collision", `function F(this:int64):int64{return this;}function F(v:string):int64{return len(v);}`, "value method conflicts"},
		{"constant collision", `const F:int64=1;function F(this:int64):int64{return this;}`, "value method conflicts"},
		{"ambiguous direct call", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{return F(1);}`, "requires member-call syntax"},
		{"ambiguous function value", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{const f=F;return f(1);}`, "requires member-call syntax"},
		{"builtin fallback", `function len(this:int64):int64{return this;}function len(this:string):int64{return 99;}function Use():int64{return len("x");}`, "requires member-call syntax"},
		{"missing receiver overload", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{return true.F();}`, "receiver type mismatch"},
		{"no implicit receiver conversion", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{return int32(1).F();}`, "receiver type mismatch"},
		{"selected signature argument type", `function F(this:int64,v:int64):int64{return v;}function F(this:string,v:string):int64{return len(v);}function Use():int64{return "x".F(1);}`, "no matching value method argument types"},
		{"selected signature arity", `function F(this:int64,v:int64):int64{return v;}function F(this:string):int64{return len(this);}function Use():int64{return int64(1).F();}`, "argument count mismatch"},
		{"local shadowing", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{const F=1;return 1.F();}`, "value method name is shadowed"},
		{"captured shadowing", `function F(this:int64):int64{return this;}function Use():int64{const F=1;const f=():int64=>1.F();return f();}`, "value method name is shadowed"},
		{"captured overloaded shadowing", `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function Use():int64{const F=1;const f=():int64=>1.F();return f();}`, "value method name is shadowed"},
		{"mutable method shadowing", `function F(this:int64):int64{return this;}function Use():int64{let F=1;const f=():int64=>1.F();return f();}`, "value method name is shadowed"},
		{"nested method shadowing", `function F(this:int64):int64{return this;}function Use():int64{let F=1;const outer=():int64=>{const inner=():int64=>1.F();return inner();};return outer();}`, "value method name is shadowed"},
		{"default method shadowing", `function F(this:int64):int64{return this;}function Use():int64{let F=1;const f=(x:int64=1.F()):int64=>x;return f();}`, "value method name is shadowed"},
		{"noncallable field priority", `function F(this:{F:int64}):int64{return 7;}function F(this:int64):int64{return this;}function Use():int64{return {F:int64(1)}.F();}`, "callee expression is not a function"},
		{"bare boolean statement", `function Use():int64{true;return 0;}`, "call statement requires"},
		{"bare integer statement", `function Use():int64{42;return 0;}`, "call statement requires"},
		{"bare string statement", `function Use():int64{"text";return 0;}`, "call statement requires"},
		{"bare array statement", `function Use():int64{[1,2];return 0;}`, "call statement requires"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, test.source+`function result():int64{return 0;}`)
			if err == nil || len(out) != 0 || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, err, diagnostic)
			}
		})
	}
	for _, source := range []string{
		`export function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}`,
		`function F(this:int64):int64{return this;}export function F(this:string):int64{return len(this);}`,
	} {
		out, diagnostic, err := invokeLibrary(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "separately named export wrapper") {
			t.Fatalf("overloaded export accepted: %v %s", err, diagnostic)
		}
	}
}

func TestCPPFrontendValueMethodOverloadsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: valueMethodOverloadSource},
		{source: valueMethodChainSource()},
		{source: `function F(this:int64):int64{return this;}function F(this:int64):int64{return this;}function result():int64{return 0;}`, reject: true},
		{source: `function F(this:int64):int64{return this;}function F(this:string):int64{return len(this);}function result():int64{return true.F();}`, reject: true},
	})
}
