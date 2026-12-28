package cppfrontendtest

import "testing"

const recordPatternsSource = `function Inc(x:int64):int64{return x+1;}
function Evaluate(x:int64):int64{
 let a=x,b=x+1;({x:a,y:b}={x:b,y:a});
 let same:int64=0;({a:same,b:same}={a:x,b:x+2});
 let records=[{x:x,row:[x,x+1]},{x:x+2,row:[x+2,x+3]}];
 let total:int64=0;
 for(let {x:value,row} of records){row[0]+=3;value+=1;total+=row[0]+value;records[0].x=77;}
 for(const {x:value} of records){if(value==77){continue;}total+=value;break;}
 const callback=(v:int64):int64=>{let a:int64=0;({x:a}={x:v});return a;};
 for(let i=0;i<2;({next:i}={next:i+1})){total+=i;}
 ({f:Inc}.f)(1);
 return total+a+b+same+records[0].row[0]+callback(x);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordPatternsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordPatternsSource, func(x int64) int64 {
		a, b := x, x+1
		a, b = b, a
		same := x + 2
		type rec struct {
			x   int64
			row [2]int64
		}
		records := [2]rec{{x, [2]int64{x, x + 1}}, {x + 2, [2]int64{x + 2, x + 3}}}
		var total int64
		for _, r := range records {
			value, row := r.x, r.row
			row[0] += 3
			value++
			total += row[0] + value
			records[0].x = 77
		}
		for _, r := range records {
			value := r.x
			if value == 77 {
				continue
			}
			total += value
			break
		}
		callback := func(v int64) int64 { a := int64(0); a = v; return a }
		for i := int64(0); i < 2; i++ {
			total += i
		}
		return total + a + b + same + records[0].row[0] + callback(x)
	})
}

func TestCPPFrontendRecordPatternsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`({x}={x:1});`, `const x=1;({x}={x:2});`, `let x=false;({x}={x:"bad"});`,
		`let x=1;({y:x}={x:2});`, `let x=1;({x}=[1]);`,
		`for(const {x} of [1]){}`, `for(const {y} of [{x:1}]){}`,
		`for(const {x} of [{x:1}]){x=2;}`, `for(const {x} of [{x:1}]){let x=2;}`,
		`for(let {x,x} of [{x:1}]){}`, `for(let {x} of [{x:1}]){}let y=x;`,
		`let x=0;({x=1}={x:2});`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid pattern accepted: %s", body)
		}
	}
}

func TestCPPFrontendRecordPatternsTraps(t *testing.T) {
	for _, body := range []string{`let x=0;({x}={x:1,unused:1/0});`, `for(const {} of [{x:1/0}]){}`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
