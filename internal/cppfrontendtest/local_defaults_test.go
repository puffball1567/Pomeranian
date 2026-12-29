package cppfrontendtest

import "testing"

const localDefaultsSource = `function Crash():int64{return 1/0;}
function Evaluate(x:int64):int64{
 const add=(a:int64,b:int64=a+2,c:int64=b+3):int64=>a+b+c;
 const text=(s:string="abc"):int64=>len(s);
 const pair=(v:[2]int64=[1,2]):int64=>v[0]+v[1];
 const skip=(v:int64=Crash()):int64=>v;
 const copied=add;let total=add(x)+add(x,4)+add(x,4,5)+copied(x,4,5);
 total+=((a:int64=7,b:int64=a+1):int64=>a+b)();
 total+=text()+text("hello")+pair()+pair([x,1])+skip(9);
 {const add=(a:int64=11):int64=>a;total+=add();}
 const consume=(v:int64=5):void=>int64(v);consume();consume(x);
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendLocalDefaultsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, localDefaultsSource, func(x int64) int64 {
		add := func(a, b, c int64) int64 { return a + b + c }
		return add(x, x+2, x+5) + add(x, 4, 7) + add(x, 4, 5) + add(x, 4, 5) + 15 + 3 + 5 + 3 + x + 1 + 9 + 11
	})
}

func TestCPPFrontendLocalDefaultsRejections(t *testing.T) {
	for _, body := range []string{
		`const f=(a:int64=1,b:int64):int64=>a+b;`,
		`const f=(a:int64="bad"):int64=>a;`,
		`const f=(a:int64=b,b:int64=1):int64=>a;f();`,
		`let n=1;const f=(a:int64=n):int64=>a;f();`,
		`let n=1;const f=(a:int64=1):int64=>a+n;f();`,
		`let n=1;((a:int64=n):int64=>a)();`,
		`const f=(a:int64=1):int64=>a;const g=f;g(1,2);`,
		`let f=(a:int64=1):int64=>a;f();`,
		`const f=(a:int64=1):int64=>a;f(1,2);`,
		`f();const f=(a:int64=1):int64=>a;`,
		`const f=(a:int64=F()):int64=>a;const F=1;`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function F():int64{return 1;}function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendLocalDefaultsTraps(t *testing.T) {
	for _, body := range []string{
		`const f=(v:int64=Crash()):int64=>v;f();`,
		`((v:int64=Crash()):int64=>v)();`,
		`const f=(v:int64=Crash()):void=>int64(v);f();`,
	} {
		checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
	}
}
