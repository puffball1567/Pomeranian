package cppfrontendtest

import (
	"strings"
	"testing"
)

const functionValuesSource = `function Inc(x:int64):int64{return x+1;}
const Twice=(x:int64):int64=>x*2;
function Choose(flag:boolean):(v:int64)=>int64{if(flag){return Inc;}return Twice;}
function Apply(f:(v:int64)=>int64,x:int64):int64{return f(x);}
function Forward(f:(v:int64)=>int64):(v:int64)=>int64{return f;}
function Default(x:int64,f:(v:int64)=>int64=Inc):int64{return f(x);}
function Ignore(x:int64):void{}
function UseVoid(f:(v:int64)=>void,x:int64):void{f(x);}
function Evaluate(x:int64):int64{
 let selected=Choose(x<0);const original=selected;selected=Inc;
 const forwarded=Forward(original);UseVoid(Ignore,x);
 let identity=(v:int64)=>v;
 return Apply(selected,identity(x))+forwarded(x)+Default(x)+Default(x,Twice);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFunctionValuesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, functionValuesSource, func(x int64) int64 {
		inc := func(x int64) int64 { return x + 1 }
		twice := func(x int64) int64 { return x * 2 }
		selected := twice
		if x < 0 {
			selected = inc
		}
		original := selected
		selected = inc
		apply := func(f func(int64) int64, x int64) int64 { return f(x) }
		forward := func(f func(int64) int64) func(int64) int64 { return f }
		forwarded := forward(original)
		return apply(selected, x) + forwarded(x) + inc(x) + twice(x)
	})
}

func TestCPPFrontendFunctionArrayCallbacks(t *testing.T) {
	source := `function Sum(a:[2]int64):int64{return a[0]+a[1];}
 function Build(x:int64):[2]int64{return [x,x+1];}
 function Run(build:(v:int64)=>[2]int64,sum:(a:[2]int64)=>int64,x:int64):int64{return sum(build(x));}
 function Recurse(n:int64,step:(v:int64)=>int64):int64{if(n<=0){return 0;}return step(n)+Recurse(n-1,step);}
 function Narrow(x:int8):int8{return x+1;}
 function Evaluate(x:int64):int64{const f=Run;const narrow:(v:int8)=>int8=Narrow;return f(Build,Sum,x)+Recurse(x&7,Identity)+int64(narrow(int8(x)));}
 function Identity(x:int64):int64{return x;}
 function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		build := func(x int64) [2]int64 { return [2]int64{x, x + 1} }
		sum := func(a [2]int64) int64 { return a[0] + a[1] }
		run := func(b func(int64) [2]int64, s func([2]int64) int64, x int64) int64 { return s(b(x)) }
		var recurse func(int64, func(int64) int64) int64
		recurse = func(n int64, step func(int64) int64) int64 {
			if n <= 0 {
				return 0
			}
			return step(n) + recurse(n-1, step)
		}
		return run(build, sum, x) + recurse(x&7, func(x int64) int64 { return x }) + int64(int8(x)+1)
	})
}

func TestCPPFrontendFunctionValueRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `function F(x:int64):int64{return x;}function N(x:int8):int8{return x;}function V():void{}function D(x:int64=1):int64{return x;}`
	for _, body := range []string{
		`let f=F;f();`, `let f=F;f(true);`, `let f=F;f(1,2);`,
		`let f=N;f(128);`, `let f=F;f=V;`, `const f=F;f=F;`,
		`let f:(v:int8)=>int8=F;`, `let f=Missing;`, `let f=result;`,
		`let f=F;const a=[f,V];`, `let f=F;let same=f==f;`,
		`let f=true?F:V;`, `let f=D;f();`, `f(1);let f=F;`,
		`let F=1;F(1);`, `let f=V;let x=f();`, `let f=(x:int64)=>x;f(false);`,
		`let f=F;switch(f){default:break;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid function value accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendFunctionTypeLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct{ typ, want string }{
		{strings.Repeat("()=>", 24) + "int64", "function type encoding limit exceeded"},
		{strings.Repeat("()=>", 34) + "int64", "type nesting limit exceeded"},
		{"(" + strings.Repeat("x:int64,", 65) + ")=>int64", "function type parameter limit exceeded"},
	} {
		out, diagnostic, err := invoke(t, frontend, "function F(f:"+test.typ+"):int64{return 0;}function result():int64{return 0;}")
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, test.want) {
			t.Fatalf("expected %s: %v %s", test.want, err, diagnostic)
		}
	}
}

func TestCPPFrontendFunctionValueTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function Crash(x:int64):int64{return x/0;}function result():int64{const f=Crash;return f(1);}`)
}
