package cppfrontendtest

import "testing"

const callableExpressionsSource = `function Inc(x:int64):int64{return x+1;}
function Twice(x:int64):int64{return x*2;}
function Choose(flag:boolean):(v:int64)=>int64{return flag?Inc:Twice;}
function Factory():(flag:boolean)=>(v:int64)=>int64{return Choose;}
function Bad():(v:int64)=>int64{let x=1/0;return Inc;}
function Evaluate(x:int64):int64{
 let functions:[2](v:int64)=>int64=[Inc,Twice];const original=functions;
 functions[x&1]=Choose(x<0);const [first,second]=functions;
 let total=first(x)+second(x)+Choose(x<0)(x)+Factory()(x>=0)(x);
 for(const [i,f] of original.entries()){total+=f(x+i);}
 const safe=true?Inc:Bad();total+=safe(x);
 return total+(x<0?Inc:Twice)(x)+[Inc,Twice][x&1](x);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendCallableExpressionsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, callableExpressionsSource, func(x int64) int64 {
		inc := func(x int64) int64 { return x + 1 }
		twice := func(x int64) int64 { return x * 2 }
		choose := func(flag bool) func(int64) int64 {
			if flag {
				return inc
			}
			return twice
		}
		factory := func() func(bool) func(int64) int64 { return choose }
		functions := [2]func(int64) int64{inc, twice}
		original := functions
		functions[x&1] = choose(x < 0)
		first, second := functions[0], functions[1]
		total := first(x) + second(x) + choose(x < 0)(x) + factory()(x >= 0)(x)
		for i, f := range original {
			total += f(x + int64(i))
		}
		return total + inc(x) + choose(x < 0)(x) + ([2]func(int64) int64{inc, twice})[x&1](x)
	})
}

func TestCPPFrontendCallableArrayComposition(t *testing.T) {
	source := `function Inc(x:int64):int64{return x+1;}function Neg(x:int64):int64{return -x;}
 function Table():[2](v:int64)=>int64{return [Inc,Neg];}
 function Ignore(x:int64):void{}
 function VoidFactory():(v:int64)=>void{return Ignore;}
 const Discard=(x:int64):void=>VoidFactory()(x);
 function Evaluate(x:int64):int64{
  let rows=[Table(),Table()];rows[1][0]=Neg;let total=0;
  for(const row of rows){for(const f of row){total+=f(x);}}
  let empty:[0](v:int64)=>int64=[];for(const f of empty){total+=f(x);}
  const voids=[Ignore];voids[0](x);(Ignore)(x);VoidFactory()(x);Discard(x);
  return total+Table()[x&1](x)+(Table())[0](x);
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		inc := func(x int64) int64 { return x + 1 }
		neg := func(x int64) int64 { return -x }
		table := func() [2]func(int64) int64 { return [2]func(int64) int64{inc, neg} }
		rows := [2][2]func(int64) int64{table(), table()}
		rows[1][0] = neg
		var total int64
		for _, row := range rows {
			for _, f := range row {
				total += f(x)
			}
		}
		return total + table()[x&1](x) + table()[0](x)
	})
}

func TestCPPFrontendCallableExpressionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `function F(x:int64):int64{return x;}function V():void{}function Get():(v:int64)=>int64{return F;}`
	for _, body := range []string{
		`Get()();`, `Get()("bad");`, `Get()(1)(2);`, `(1)(2);`,
		`let a=[F];a[0]();`, `let a=[F];a[true](1);`, `let a=[F];a[1](1);`,
		`const a=[F];a[0]=F;`, `let a=[F];a[0]=V;`, `let a=[F];a[0]+=F;`,
		`let a=[F];let same=a==a;`, `let a=[[F]];let same=a!=a;`,
		`let f=true?F:V;`, `let a=[F];a[0]&&=F;`, `let f=(x:int64)=>x;f("bad");`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid callable expression accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendCallableExpressionTraps(t *testing.T) {
	prefix := `function F(x:int64):int64{return x;}function Crash():int64{return 1/0;}function Bad():(v:int64)=>int64{let x=Crash();return F;}`
	for _, body := range []string{`return Bad()(1);`, `return (true?Bad():F)(1);`, `let a=[F];let i=1;return a[i](0);`, `return (F)(Crash());`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`}`) })
	}
}
