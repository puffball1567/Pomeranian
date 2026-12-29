package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayConcatSource = `function Join(a:[1]int64,b:[2]int64):[3]int64{return concat(a,b);}
function Evaluate(x:int64):int64{
 let a=[x];let b=[x+1,x+2];let joined=Join(a,b);joined[0]+=5;a[0]+=9;
 const [head,...tail]=concat(a,b,[x+3]);
 const rows=concat([[x,x+1]],[[x+2,x+3]]);
 let records=concat([{value:x}],[{value:x+1}]);records[0].value++;
 const empty:[0]int64=[];const none=concat(empty,[]);
 const narrow:[3]uint8=concat([1],[2,3]);
 const cb=(v:int64):int64=>v+2;const callbacks=concat([cb],[],[cb]);
 const flags=concat([true],[false,true]);
 let total=0;for(const value of concat([x],[],[x+1])){total+=value;}
 concat(empty,empty);
 return joined[0]+a[0]+head+tail[2]+rows[1][0]+records[0].value+len(none)+int64(narrow[2])+callbacks[1](x)+(flags[2]?1:0)+total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayConcatDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayConcatSource, func(x int64) int64 {
		a, b := [1]int64{x}, [2]int64{x + 1, x + 2}
		joined := [3]int64{a[0], b[0], b[1]}
		joined[0] += 5
		a[0] += 9
		combined := [4]int64{a[0], b[0], b[1], x + 3}
		rows := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		records := [2]struct{ value int64 }{{x}, {x + 1}}
		records[0].value++
		cb := func(v int64) int64 { return v + 2 }
		callbacks := [2]func(int64) int64{cb, cb}
		var total int64
		for _, v := range [2]int64{x, x + 1} {
			total += v
		}
		return joined[0] + a[0] + combined[0] + combined[3] + rows[1][0] + records[0].value + 3 + callbacks[1](x) + 1 + total
	})
}

func TestCPPFrontendArrayConcatRejections(t *testing.T) {
	for _, body := range []string{`const a=concat();`, `const a=concat([1]);`, `const a=concat(1,[2]);`, `const a=[1];const b=[true];const c=concat(a,b);`, `const a=concat([[1]],[[1,2]]);`, `const a=concat([],[]);`, `const a:[2]uint8=concat([256],[0]);`, `const a:[3]int64=concat([1],[2]);`, `const a=concat([{x:1}],[{y:2}]);`, `const a=concat([1],[2]);a[0]=3;`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid concat: %s", body)
		}
	}
	for _, decl := range []string{`function F(a:[4096]int64,b:[1]int64):[4096]int64{return concat(a,b);}`, `function F(a:[2048][2]int64,b:[1][2]int64):[2048][2]int64{return concat(a,b);}`} {
		out, d, e := invoke(t, buildFrontend(t), decl+`function result():int64{return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatal("concat size limit ignored")
		}
	}
	out, d, e := invoke(t, buildFrontend(t), `function result():int64{const a=concat(`+strings.Repeat(`[1],`, 64)+`[1]);return 0;}`)
	if e == nil || len(out) != 0 || d == "" {
		t.Fatal("concat argument limit ignored")
	}
}

func TestCPPFrontendArrayConcatSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function A():[1]int64{return [1];}function B():[1]int64{return [2];}function result():int64{return concat(A(),B())[1];}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatal("concat duplicates inputs")
	}
}

func TestCPPFrontendArrayConcatTraps(t *testing.T) {
	for _, body := range []string{`concat([1/0],[2]);`, `const a=concat([1],[1/0]);`, `const a=concat([1],[],[1/0]);`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArrayConcatShadowing(t *testing.T) {
	checkScalarLoopDifferential(t, `function concat(a:int64,b:int64):int64{return a+b;}function Evaluate(x:int64):int64{return concat(x,3);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 3 })
}
