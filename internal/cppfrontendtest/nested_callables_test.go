package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nestedCallableDeclarations = `type Point={x:int64,y:int64};
function Add(this:Point,v:int64=this.y):int64{this.x+=v;return this.x+this.y;}
function Add(this:int64,v:int64=this%3):int64{return this+v;}
function Identity(v:int64):int64{return v;}
function Empty():void{}
`

const nestedCallableEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;const values=[n,n+1];const ordinary=Identity;
 const f=(v:int64=n):int64=>n+v;
 const alias=f;
 const g=(v:int64=alias()):int64=>f(v)+alias(v)+n;
 const h=(v:int64=g()):int64=>g(v)+((z:int64):int64=>f(z))(v);
 let total=g()+h()+h(2)+g(3);
 {const n=999;const f=():int64=>777;total+=h(4);}
 const mapped=map(values,(v:int64,index:int64):int64=>h(v)+index);
 const sum=reduce(values,(acc:int64,v:int64):int64=>acc+g(v),0);
 const pred=(v:int64):boolean=>f(v)>n;
 const inverse=(v:int64):boolean=>!pred(v);
 total+=mapped[0]+mapped[1]+sum+countIf(values,inverse);
 let point:Point={x:n,y:4};const method=point.Add;const methodAlias=method;point.x=999;
 const invoke=(v:int64=methodAlias()):int64=>method(v)+methodAlias(v);
 const invokeAlias=invoke;
 const methodInputs:int64[2]=[1,2];
 const methodMapped=map(methodInputs,(v:int64):int64=>invokeAlias(v));
 total+=invoke()+invokeAlias(2)+methodMapped[0]+methodMapped[1]+point.x;
 const fields={f:ordinary};
 const fieldCall=():int64=>{const callback=fields.f;return callback(9)+f(1);};
 total+=fieldCall();
 const safe=(v:int64=1/0):int64=>n+v;
 const bypass=():int64=>safe(7);total+=bypass();
 const action=(v:int64=n):void=>int64(f(v));const actionAlias=action;
 const run=(v:int64=n):void=>{actionAlias(v);action?.(v);Empty();};
 run();forEach(values,(v:int64):void=>run(v));
 for(const value of [1,2]){const step=(v:int64):int64=>value+v;const use=():int64=>step(3);total+=use();}
 const nested=():int64=>{const a=(v:int64):int64=>alias(v);const b=():int64=>a(5);return b();};
 return total+nested()+((v:int64=g()):int64=>v+f(1))();
}`

const nestedCallableSource = nestedCallableDeclarations + nestedCallableEvaluate + `function result():int64{return Evaluate(5);}`

func nestedCallableOracle(x int64) int64 {
	n := x % 31
	values := [2]int64{n, n + 1}
	f := func(v int64) int64 { return n + v }
	alias := f
	g := func(v int64) int64 { return f(v) + alias(v) + n }
	h := func(v int64) int64 { return g(v) + f(v) }
	total := g(alias(n)) + h(g(alias(n))) + h(2) + g(3) + h(4)
	var mapped [2]int64
	sum := int64(0)
	count := int64(0)
	pred := func(v int64) bool { return f(v) > n }
	inverse := func(v int64) bool { return !pred(v) }
	for i, v := range values {
		mapped[i] = h(v) + int64(i)
		sum += g(v)
		if inverse(v) {
			count++
		}
	}
	total += mapped[0] + mapped[1] + sum + count
	point := boundMethodPoint{n, 4}
	method := point.Add
	methodAlias := method
	point.x = 999
	invoke := func(v int64) int64 { return method(v) + methodAlias(v) }
	invokeAlias := invoke
	total += invoke(methodAlias(4)) + invokeAlias(2) + invokeAlias(1) + invokeAlias(2) + point.x
	fields := struct{ f func(int64) int64 }{func(v int64) int64 { return v }}
	fieldCall := func() int64 { return fields.f(9) + f(1) }
	total += fieldCall()
	safe := func(v int64) int64 { return n + v }
	bypass := func() int64 { return safe(7) }
	total += bypass()
	for _, value := range [2]int64{1, 2} {
		step := func(v int64) int64 { return value + v }
		use := func() int64 { return step(3) }
		total += use()
	}
	nested := func() int64 {
		a := func(v int64) int64 { return alias(v) }
		b := func() int64 { return a(5) }
		return b()
	}
	return total + nested() + g(alias(n)) + f(1)
}

func TestCPPFrontendNestedCallablesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, nestedCallableSource, nestedCallableOracle)
}
func TestCPPFrontendNestedCallablesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, nestedCallableSource, nestedCallableOracle)
}

func nestedCallableDiamondSource(levels int) string {
	var source strings.Builder
	source.WriteString(`function Evaluate(x:int64):int64{const base=x%31;const f0=(v:int64):int64=>base+v;`)
	for i := 1; i <= levels; i++ {
		fmt.Fprintf(&source, `const alias%d=f%d;const f%d=(v:int64):int64=>f%d(v)+alias%d(v);`, i, i-1, i, i-1, i)
	}
	fmt.Fprintf(&source, `return f%d(2);}function result():int64{return Evaluate(5);}`, levels)
	return source.String()
}

func TestCPPFrontendNestedCallableEnvironmentDeduplication(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), nestedCallableDiamondSource(24))
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	lifted := 0
	for _, fn := range m.Functions {
		if strings.HasPrefix(fn.Name, "$arrow_") {
			lifted++
			if len(fn.Parameters) != 2 {
				t.Fatalf("shared environment grew in %s: %d parameters", fn.Name, len(fn.Parameters))
			}
		}
	}
	if lifted != 25 {
		t.Fatalf("expected 25 lifted callables, got %d", lifted)
	}
	for _, marker := range []string{"local-function-ref", "bound-capture", "method-shadow", "checked-value", "captured_callables", "$bound-callable", `"op":"function-ref"`, `"op":"indirect-call"`} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("private marker %s escaped into KIR", marker)
		}
	}
	checkScalarLoopDifferential(t, nestedCallableDiamondSource(8), func(x int64) int64 { return (x%31 + 2) * 256 })
}
