package cppfrontendtest

import "testing"

const arraysSource = `function Change(a:int64[3]):int64[3]{a[0]=a[0]+7;return a;}
function Evaluate(x:int64):int64{
 let a:int64[3]=[x,x+1,x+2];let b=a;b[1]=x*2;
 const c=Change(b);let total:int64=0;
 for(let i=0;i<len(a);i++){total+=a[i]+b[i]+c[i];}
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraysDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraysSource, func(x int64) int64 {
		a := [3]int64{x, x + 1, x + 2}
		b := a
		b[1] = x * 2
		change := func(a [3]int64) [3]int64 { a[0] += 7; return a }
		c := change(b)
		var total int64
		for i := range a {
			total += a[i] + b[i] + c[i]
		}
		return total
	})
}

func TestCPPFrontendArraysRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let a:int64[2]=[1];return 0;`, `let a:uint8[1]=[256];return 0;`,
		`let a=[1,true];return 0;`, `let a=[];return 0;`,
		`let a=[1];return a[-1];`, `let a=[1];return a[1];`,
		`let a=[1];return a[true];`, `return 1[0];`,
		`let a=[1];a[0]="bad";return 0;`, `const a=[1];a[0]=2;return 0;`,
		`a[0]=2;let a=[1];return 0;`, `let a=[1];a[1]=2;return 0;`,
		`let a:int8[4097]=[1];return 0;`, `let a:int64[2][2]=[[1,2],[3]];return 0;`,
		`return len(1);`, `return len();`, `let a=[1];return a<a?1:0;`,
		`let a=[1];a[0]&&=true;return 0;`, `let a=[1];switch(a){default:return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid array accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendArrayTraps(t *testing.T) {
	for _, body := range []string{
		`let a=[1];let i=1;return a[i];`,
		`let a=[1];let i=-1;a[i]=2;return 0;`,
		`let a:int64[2]=[1,Crash()];return len(a);`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"}function Crash():int64{return 1/0;}")
		})
	}
}
