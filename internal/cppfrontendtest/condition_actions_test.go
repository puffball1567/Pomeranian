package cppfrontendtest

import (
	"strings"
	"testing"
)

// Scoped initializers compose ordinary indexed writes and checked destructuring
// targets with the same snapshot and assignment order as other statements.
const conditionActionsValidSource = `function UnusedInitializer():int64{return 1000007;}
function Ignore(x:int64):void{return;}
function Evaluate(x:int64):int64{
 let n=x;let total:int64=0;
 if(n+=1;n<0){total+=n;}else if(n*=2;n==0){total+=7;}else{total+=n+3;}
 let row=[x,x+1];let p={a:x,b:x+2};
 if([n,row[0]]=[n+1,row[0]+2];true){total+=row[0];}
 if(row[0]+=3,p.b+=5,Ignore(n);p.b<0){total+=row[0];}else{total+=p.b;}
 let a=x;let tail=[x+1];
 if([a,...tail]=[tail[0],a];a<0){total+=a;}else{total+=tail[0];}
 let rest={b:x};if(({a,...rest}={a:rest.b,b:a});true){total+=a+rest.b;}
 switch(n=x,n+=2;n<0){case true:total+=n;break;default:total+=n+1;}
 if(true){}else if(n=UnusedInitializer();true){total++;}
 if((():boolean=>{const value=true;return value;})()){total++;}
 for(let i=0;i<3;i++){if(n=i,n++;n==2){continue;}total+=n;}
 return total+n+row[0]+p.b;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendConditionActionsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, conditionActionsValidSource, func(x int64) int64 {
		n, total := x, int64(0)
		n++
		if n < 0 {
			total += n
		} else {
			n *= 2
			if n == 0 {
				total += 7
			} else {
				total += n + 3
			}
		}
		row := [2]int64{x, x + 1}
		p := struct{ a, b int64 }{x, x + 2}
		n++
		row[0] += 2
		total += row[0]
		row[0] += 3
		p.b += 5
		if p.b < 0 {
			total += row[0]
		} else {
			total += p.b
		}
		a, tail := x, [1]int64{x + 1}
		a, tail = tail[0], [1]int64{a}
		if a < 0 {
			total += a
		} else {
			total += tail[0]
		}
		rest := struct{ b int64 }{x}
		a, rest = rest.b, struct{ b int64 }{a}
		total += a + rest.b
		n = x
		n += 2
		if n < 0 {
			total += n
		} else {
			total += n + 1
		}
		total++
		for i := int64(0); i < 3; i++ {
			n = i
			n++
			if n == 2 {
				continue
			}
			total += n
		}
		return total + n + row[0] + p.b
	})
}

func TestCPPFrontendConditionActionsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`if(x=1;true){}`, `const x=1;if(x=2;true){}`, `let x=0;if(x=1;){}`,
		`let x=0;if(x="text";true){}`, `let x=0;if(x=1,x){}`,
		`let x=0;if(x=1;[1]){}`, `let x=0;if(x=1,;true){}`,
		`let x=0;let row=[0];if([x,row[1]]=[1,2];true){}`,
		`let x=0;switch(x=1;[x]){default:break;}`,
		`if(;true){}`, `let x=0;if(x=1,let y=2;true){}`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid condition actions: %s", body)
		}
	}
}

func TestCPPFrontendConditionActionsSingleEvaluation(t *testing.T) {
	for _, stmt := range []string{`if(n=Value();n>0){return n;}return 0;`, `switch(n=Value();n){case 1:return n;default:return 0;}`} {
		out, d, e := invoke(t, buildFrontend(t), `function Value():int64{return 1;}function result():int64{let n=0;`+stmt+`}`)
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		if strings.Count(string(out), `"op":"call"`) != 1 {
			t.Fatal("action call must occur once")
		}
	}
}

func TestCPPFrontendConditionActionsTraps(t *testing.T) {
	for _, body := range []string{`let x=0;if(x=1/0;false){}`, `let x=0;switch(x=1/0;0){}`, `let x=0;if(false){}else if(x=1/0;false){}`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
