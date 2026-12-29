package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendMethodArgumentsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, source, diagnostic string }{
		{"duplicate types", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,y:int64):int64{return y;}`, "duplicate value method receiver"},
		{"return only", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:int64):boolean{return true;}`, "duplicate value method receiver"},
		{"default only", `function F(this:int64,x:int64=1):int64{return x;}function F(this:int64,x:int64=2):int64{return x;}`, "duplicate value method receiver"},
		{"alias types", `type N=int64;function F(this:N,x:N):int64{return x;}function F(this:int64,x:int64):int64{return x;}`, "duplicate value method receiver"},
		{"ambiguous defaults", `function F(this:int64,x:int64=1):int64{return x;}function F(this:int64,x:boolean=true):int64{return 2;}function Use():int64{return int64(1).F();}`, "ambiguous value method call"},
		{"ambiguous prefix", `function F(this:int64,x:int64,y:int64=1):int64{return x;}function F(this:int64,x:int64):int64{return x;}function Use():int64{return int64(1).F(2);}`, "ambiguous value method call"},
		{"ambiguous numeric conversions", `function F(this:int64,x:int32):int64{return int64(x);}function F(this:int64,x:boolean):int64{return 2;}function Use():int64{return int64(1).F(int64(2));}`, "ambiguous value method call"},
		{"ambiguous width conversions", `function F(this:int64,x:int32):int64{return int64(x);}function F(this:int64,x:int64):int64{return x;}function Use():int64{return int64(1).F(uint32(2));}`, "ambiguous value method call"},
		{"no arity", `function F(this:int64):int64{return this;}function F(this:int64,x:int64):int64{return x;}function Use():int64{return int64(1).F(2,3);}`, "argument count mismatch"},
		{"untyped method binding", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function Use():int64{const f=int64(1).F;return 0;}`, "requires a function type annotation"},
		{"wrong method annotation", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function Use():int64{const f:(x:string)=>int64=int64(1).F;return 0;}`, "annotation selects no overload"},
		{"wrong return annotation", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function Use():int64{const f:(x:int64)=>boolean=int64(1).F;return 0;}`, "annotation selects no overload"},
		{"no result ranking", `function F(this:int64,x:int64=1):int64{return x;}function F(this:int64,x:boolean=true):boolean{return x;}function Use():int64{return int64(1).F();}`, "ambiguous value method call"},
		{"bound escape", `type C=(x:int64)=>int64;function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function Use():C{const f:C=int64(1).F;return f;}`, "may only be directly invoked"},
		{"public overloaded name", `export function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}`, "separately named export wrapper"},
		{"lexical shadow", `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function Use():int64{const F=1;return int64(1).F(2);}`, "name is shadowed"},
		{"contextless null", `type A=(x:int64)=>int64;type B=(x:boolean)=>int64;function F(this:int64,x:A):int64{return 1;}function F(this:int64,x:B):int64{return 2;}function Use():int64{return int64(1).F(null);}`, "contextual function signature"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, d, e := invoke(t, frontend, test.source+`function result():int64{return 0;}`)
			if e == nil || len(out) != 0 || !strings.Contains(d, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, e, d)
			}
		})
	}
}

func TestCPPFrontendMethodArgumentsTraps(t *testing.T) {
	const prefix = `function F(this:int64,v:int64=1/0):int64{return this+v;}function F(this:int64,v:boolean):int64{return this;}`
	for _, body := range []string{`return int64(1).F();`, `return int64(1).F(int64(1)/0);`, `const f:(v:int64)=>int64=int64(1).F;return f();`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`}`)
		})
	}
}

func TestCPPFrontendMethodArgumentsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: methodArgumentSource},
		{source: methodArgumentBytesSource},
		{source: `function F(this:int64,x:int64=1):int64{return x;}function F(this:int64,x:boolean=true):int64{return 2;}function result():int64{return int64(1).F();}`, reject: true},
		{source: `function F(this:int64,x:int64):int64{return x;}function F(this:int64,x:boolean):int64{return 2;}function result():int64{const f=int64(1).F;return 0;}`, reject: true},
	})
}
