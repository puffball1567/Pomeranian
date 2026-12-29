package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendFunctionOverloadsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, source, diagnostic string }{
		{"duplicate parameters", `function F(x:int64):int64{return x;}function F(y:int64):int64{return y;}`, "duplicate function"},
		{"return only", `function F(x:int64):int64{return x;}function F(x:int64):boolean{return true;}`, "duplicate function"},
		{"defaults only", `function F(x:int64=1):int64{return x;}function F(x:int64=2):int64{return x;}`, "duplicate function"},
		{"canonical aliases", `type N=int64;function F(x:N):int64{return x;}function F(x:int64):int64{return x;}`, "duplicate function"},
		{"const collision", `const F:int64=1;function F(x:int64):int64{return x;}`, "conflicts with non-function declaration"},
		{"arrow collision", `const F=(x:int64):int64=>x;function F(x:boolean):int64{return 2;}`, "conflicts with non-function declaration"},
		{"duplicate arrow names", `const F=(x:int64):int64=>x;const F=(x:boolean):int64=>2;`, "conflicts with non-function declaration"},
		{"ambiguous defaults", `function F(x:int64=1):int64{return x;}function F(x:boolean=true):int64{return 2;}function Use():int64{return F();}`, "ambiguous function overload call"},
		{"ambiguous prefix", `function F(x:int64,y:int64=1):int64{return x;}function F(x:int64):int64{return x;}function Use():int64{return F(2);}`, "ambiguous function overload call"},
		{"no result ranking", `function F(x:int64=1):int64{return x;}function F(x:boolean=true):boolean{return x;}function Use():int64{return F();}`, "ambiguous function overload call"},
		{"ambiguous numeric conversions", `function F(x:int32):int64{return int64(x);}function F(x:boolean):int64{return 2;}function Use():int64{return F(int64(2));}`, "ambiguous function overload call"},
		{"bad arity", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function Use():int64{return F(2,3);}`, "argument count mismatch"},
		{"no value context", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function Use():int64{const f=F;return 0;}`, "requires a function type context"},
		{"wrong value context", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function Use():int64{const f:(x:string)=>int64=F;return 0;}`, "context selects no overload"},
		{"wrong result context", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function Use():int64{const f:(x:int64)=>boolean=F;return 0;}`, "context selects no overload"},
		{"pointer default not carried", `function F(x:int64=1):int64{return x;}function F(x:boolean):int64{return 2;}function Invoke(f:(x:int64)=>int64):int64{return f();}function Use():int64{const f:(x:int64)=>int64=F;return Invoke(f);}`, "indirect call argument count mismatch"},
		{"early null ambiguity", `type A=(x:int64)=>int64;type B=(x:boolean)=>int64;function F(f:A,k:boolean):int64{return 1;}function F(f:B,k:string):int64{return 2;}function Use():int64{return F(null,true);}`, "contextual function signature"},
		{"lexical noncallable", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function Use():int64{const F=1;return F(2);}`, "callee expression is not a function"},
		{"void argument", `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function V():void{}function Use():int64{return F(V());}`, "void call cannot be used"},
		{"public overload", `export function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}`, "separately named export wrapper"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, test.source+`function result():int64{return 0;}`)
			if err == nil || len(out) != 0 || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, err, diagnostic)
			}
		})
	}
	if out, d, e := invoke(t, frontend, `function result():int64{return 0;}function result(x:int64):int64{return x;}`); e == nil || len(out) != 0 || !strings.Contains(d, "entry cannot be an overloaded function") {
		t.Fatalf("overloaded entry accepted: %v %s", e, d)
	}
}

func TestCPPFrontendFunctionOverloadsTraps(t *testing.T) {
	const prefix = `function F(x:int64=1/0):int64{return x;}function F(x:boolean):int64{return 3;}`
	for _, body := range []string{`return F();`, `return F(int64(1)/int64(0));`, `const f:(x:int64)=>int64=F;return f(1/0);`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`}`)
		})
	}
}

func TestCPPFrontendFunctionOverloadsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: functionOverloadSource},
		{source: functionOverloadBytesSource},
		{source: `function F(x:int64=1):int64{return x;}function F(x:boolean=true):int64{return 2;}function result():int64{return F();}`, reject: true},
		{source: `function F(x:int64):int64{return x;}function F(x:boolean):int64{return 2;}function result():int64{const f=F;return 0;}`, reject: true},
	})
}
