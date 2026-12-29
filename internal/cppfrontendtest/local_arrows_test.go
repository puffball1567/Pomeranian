package cppfrontendtest

import (
	"strings"
	"testing"
)

const localArrowsSource = `type Callback=(value:int64)=>int64;
function Inc(x:int64):int64{return x+1;}
function Ignore(x:int64):void{}
function Factory():Callback{return (x:int64):int64=>Inc(x);}
function Apply(f:Callback,x:int64):int64{return f(x);}
function Evaluate(x:int64):int64{
 const twice=(value:int64):int64=>value*2;
 let copied:Callback=twice;copied=(value:int64):int64=>value-1;
 const callbacks=[twice,copied,Factory()];let total=0;
 for(const callback of callbacks){total+=callback(x);}
 const discard=(value:int64):void=>Ignore(value);discard(x);
 const nested=():Callback=>(value:int64):int64=>value+3;
 return total+Apply((value:int64):int64=>value+2,x)+nested()(x);
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendLocalArrowsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, localArrowsSource, func(x int64) int64 {
		twice := func(value int64) int64 { return value * 2 }
		copied := func(value int64) int64 { return value - 1 }
		factory := func() func(int64) int64 { return func(value int64) int64 { return value + 1 } }
		callbacks := [3]func(int64) int64{twice, copied, factory()}
		var total int64
		for _, callback := range callbacks {
			total += callback(x)
		}
		return total + (x + 2) + (x + 3)
	})
}

func TestCPPFrontendLocalArrowRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `function F(x:int64):int64{return x;}type Callback=(x:int64)=>int64;`
	for _, body := range []string{
		`let x=1;let f=(v:int64):int64=>v+x;`,
		`let F=1;let f=(v:int64):int64=>F(v);`,
		`let f=(v:int64):int64=>F(v);let F=1;`,
		`let f=(v:int64):int64=>f(v);`,
		`let f=(v:int64):Callback=>(x:int64):int64=>x+v;`,
		`let f=(v:int64):int64=>Unknown(v);`,
		`let f=(v:int64):string=>v;`,
		`let f=(v:int64):int64=>"bad";`,
		`let f=(v:int64="bad"):int64=>v;`,
		`let f=(v:int64):int64=>{let x=v;};`,
		`let f=(v:int64,v:int64):int64=>v;`,
		`let f=(v:int64):void=>v;`,
		`let f=(v:int64)=>{if(v==0){return true;}return v;};`,
		`let f=(v:int64):int64=>v;f("bad");`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid arrow accepted: %s: %v", body, err)
		}
	}
	for _, body := range []string{
		`let F=1;let f=(v:int64):int64=>F(v);`,
		`let f=(v:int64):int64=>F(v);let F=1;`,
	} {
		_, diagnostic, _ := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if !strings.Contains(diagnostic, "local arrow capture is not supported: F") {
			t.Fatalf("lost lexical shadowing: %s", diagnostic)
		}
	}
}

func TestCPPFrontendLocalArrowTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function result():int64{const fail=(x:int64):int64=>x/0;return fail(1);}`)
}
