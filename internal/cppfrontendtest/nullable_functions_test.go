package cppfrontendtest

import "testing"

const nullableFunctionsSource = `type Callback=(value:int64)=>int64;
type Sink=(value:int64)=>void;
function Inc(x:int64):int64{return x+1;}
function Choose(flag:boolean):Callback{return flag?Inc:null;}
function Apply(x:int64,f:Callback=null):int64{if(f!==null){return f(x);}return x;}
function Evaluate(x:int64):int64{
 let f:Callback=null;let total=Apply(x);
 if(null===f){f=Choose(x<0);}
 if(f!=null){total+=f(x);}
 let table:[3]Callback=[null,Inc,null];table[2]=f;
 for(const callback of table){if(null!=callback){total+=callback(x);}}
 table[1]=null;
 const [first,second]=table;
 if(first==null && second===null){total+=2;}
 let sink:Sink=null;
 if(sink!==null){sink(x);}
 const skipped=Choose(false)!==null && Choose(false)(x)>0;
 if(skipped){return 99;}
 f=null;if(f===null){total+=3;}
 return total;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendNullableFunctionsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, nullableFunctionsSource, func(x int64) int64 {
		inc := func(x int64) int64 { return x + 1 }
		var f func(int64) int64
		if x < 0 {
			f = inc
		}
		total := x
		if f != nil {
			total += f(x)
		}
		table := [3]func(int64) int64{nil, inc, f}
		for _, callback := range table {
			if callback != nil {
				total += callback(x)
			}
		}
		return total + 5
	})
}

func TestCPPFrontendNullableFunctionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(x:int64)=>int64;function F(x:int64):int64{return x;}`
	for _, body := range []string{
		`let f=null;`, `let f=[null,F];`, `let f:int64=null;`,
		`let f:boolean=null;`, `let f:Callback=null;let b=f==F;`,
		`let b=null==null;`, `let b=null==1;`, `let b=true!=null;`,
		`let f:Callback=null;let b=f<null;`, `let f:Callback=null;let b=f+null;`,
		`let f:Callback=null;if(f){return 1;}`, `let f:Callback=null;let b=!f;`,
		`let f:Callback=null;f("bad");`, `const f:Callback=null;f=F;`,
		`let null=F;`, `let f:Callback=true?null:1;`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid null use accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendNullableFunctionTraps(t *testing.T) {
	prefix := `type Callback=(x:int64)=>int64;function Empty():Callback{return null;}`
	for _, body := range []string{
		`let f:Callback=null;return f(1);`,
		`let table:[1]Callback=[null];return table[0](1);`,
		`return Empty()(1);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`}`) })
	}
}
