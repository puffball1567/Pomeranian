package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const functionOverloadDeclarations = `type Point={x:int64,y:int64};
type C=(v:int64)=>int64;type Text=(v:string)=>int64;
function Pick(v:int64=3):int64{return v+1;}
function Pick(v:int32):int64{return int64(v)-2;}
function Pick(v:boolean):int64{return v?7:-7;}
function Pick(v:string):int64{return len(v);}
function Pick(v:[2]int64):int64{v[0]+=2;return v[0]-v[1];}
function Pick(v:Point):int64{v.x+=2;return v.x+v.y;}
function Pick(v:C):int64{return v(5)+9;}
function Pick(a:int64,b:int64):int64{return a-b;}
function Walk(n:int64):int64{return n<=0?0:Walk(n-1)+1;}
function Walk(n:boolean):int64{return n?Walk(int64(3)):0;}
function Context(kind:boolean,values:[0]int64):int64{return len(values)+11;}
function Context(kind:string,values:[0]string):int64{return len(values)+13;}
function Nullable(kind:boolean,f:C):int64{return f==null?17:f(3);}
function Nullable(kind:string,f:Text):int64{return f==null?19:f(kind);}
function Choose():C{return Pick;}
function Apply(f:C,n:int64):int64{return f(n);}
function Default(n:int64,f:C=Pick):int64{return f(n);}
function Ignore(v:int64):void{}
function Ignore(v:string):void{}
function Skip(v:int64=1/0):int64{return v;}
function Skip(v:boolean):int64{return v?23:29;}
`

const functionOverloadEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;const pair:[2]int64=[n,4];const point:Point={x:n,y:6};
 let total=Pick()+Pick(n)+Pick(int32(3))+Pick(n<0)+Pick("A\x00\xff");
 total+=Pick(pair)+Pick(point)+Pick(7,3)+Pick((v:int64):int64=>v+2);
 const f:C=Pick;const alias=f;let current:C=Pick;current=(v:int64):int64=>v*2;
 const nested=(v:int64=Pick(n)):int64=>alias(v)+Pick(v<0);
 const calls:[2]C=[Pick,Choose()];const row:{f:C}={f:Pick};
 const mapped=map([n,int64(2)],alias);
 total+=nested()+nested(4)+calls[0](2)+calls[1](3)+row.f(4)+mapped[0]+mapped[1];
 total+=Apply(Pick,n)+Default(n)+current(5)+Pick(Choose())+Walk(n%5)+Walk(true);
 total+=Context(true,[])+Context("X",[])+Nullable(true,null)+Nullable("X",null);
 const optional:C=null;const selected:C=optional??Pick;const conditional:C=n<0?Pick:Choose();
 total+=selected(6)+conditional(7)+Skip(int64(8))+Skip(true);
 Ignore(1);Ignore("x");const ignore:(v:int64)=>void=Ignore;ignore?.(2);
 {const Pick=(v:int64):int64=>v*3;total+=Pick(4);}
 return total+pair[0]+point.x;
}`

const functionOverloadSource = functionOverloadDeclarations + functionOverloadEvaluate + `function result():int64{return Evaluate(5);}`

func overloadNumber(v int64) int64 { return v + 1 }
func overloadNarrow(v int32) int64 { return int64(v) - 2 }
func overloadBool(v bool) int64 {
	if v {
		return 7
	}
	return -7
}
func overloadText(v string) int64 { return int64(len(v)) }
func overloadPair(v [2]int64) int64 {
	v[0] += 2
	return v[0] - v[1]
}
func overloadPoint(v boundMethodPoint) int64 {
	v.x += 2
	return v.x + v.y
}
func overloadCallback(f func(int64) int64) int64 { return f(5) + 9 }
func overloadTwo(a, b int64) int64               { return a - b }
func overloadWalk(n int64) int64 {
	if n <= 0 {
		return 0
	}
	return overloadWalk(n-1) + 1
}

// Distinct Go operations implement the cases independently: Go has no named
// function overloading, and the oracle does not inspect generated KIR targets.
func functionOverloadOracle(x int64) int64 {
	n := x % 31
	pair := [2]int64{n, 4}
	point := boundMethodPoint{n, 6}
	total := overloadNumber(3) + overloadNumber(n) + overloadNarrow(3) + overloadBool(n < 0) + overloadText("A\x00\xff")
	total += overloadPair(pair) + overloadPoint(point) + overloadTwo(7, 3) + overloadCallback(func(v int64) int64 { return v + 2 })
	f := overloadNumber
	alias := f
	current := func(v int64) int64 { return v * 2 }
	nested := func(v int64) int64 { return alias(v) + overloadBool(v < 0) }
	calls := [2]func(int64) int64{overloadNumber, overloadNumber}
	row := struct{ f func(int64) int64 }{overloadNumber}
	total += nested(overloadNumber(n)) + nested(4) + calls[0](2) + calls[1](3) + row.f(4) + alias(n) + alias(2)
	apply := func(f func(int64) int64, n int64) int64 { return f(n) }
	total += apply(overloadNumber, n) + overloadNumber(n) + current(5) + overloadCallback(overloadNumber) + overloadWalk(n%5) + overloadWalk(3)
	total += 11 + 13 + 17 + 19
	var optional func(int64) int64
	selected := optional
	if selected == nil {
		selected = overloadNumber
	}
	total += selected(6) + overloadNumber(7) + 8 + 23 + 12
	return total + pair[0] + point.x
}

func TestCPPFrontendFunctionOverloadsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, functionOverloadSource, functionOverloadOracle)
}

func TestCPPFrontendFunctionOverloadsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, functionOverloadSource, functionOverloadOracle)
}

func TestCPPFrontendFunctionOverloadsLowering(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), functionOverloadSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, f := range m.Functions {
		if strings.HasPrefix(f.Name, "$overload_") {
			count++
		}
	}
	if count != 18 {
		t.Fatalf("expected 18 private overload targets, got %d", count)
	}
	for _, marker := range []string{"checked-value", "local-function-ref", "bound-capture", "function_overload_name"} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("private marker escaped into KIR: %s", marker)
		}
	}
}
