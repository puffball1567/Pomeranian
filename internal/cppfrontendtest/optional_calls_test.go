package cppfrontendtest

import "testing"

const optionalCallsSource = `type Callback=(x:int64)=>int64;type Sink=(x:int64)=>void;
function Inc(x:int64):int64{return x+1;}
function Ignore(x:int64):void{}
function Crash():int64{return 1/0;}
function Maybe(flag:boolean):Callback{return flag?Inc:null;}
function Evaluate(x:int64):int64{
 const absent:Callback=null;absent?.(Crash());
 let callback:Callback=Inc;callback?.(x);callback=null;callback?.(Crash());
 const functions:[2]Callback=[null,Inc];functions[0]?.(Crash());functions[1]?.(x);
 Maybe(false)?.(Crash());Maybe(true)?.(x);
 const sink:Sink=Ignore;sink?.(x);
 const empty:Sink=null;empty?.(Crash());
 const invoke=(f:Sink,value:int64):void=>f?.(value);invoke(empty,x);invoke(sink,x);
 const base=x;((v:int64):int64=>base+v)?.(1);
 (functions[x&1])?.(x);
 return x+7;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendOptionalCallsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, optionalCallsSource, func(x int64) int64 {
		inc := func(v int64) int64 { return v + 1 }
		var absent func(int64) int64
		if absent != nil {
			panic("unexpected callback")
		}
		callbacks := [2]func(int64) int64{nil, inc}
		if f := callbacks[x&1]; f != nil {
			f(x)
		}
		return x + 7
	})
}

func TestCPPFrontendOptionalCallRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(x:int64)=>int64;function F(x:int64):int64{return x;}`
	for _, body := range []string{
		`let f=F;let value=f?.(1);`, `let f=F;return f?.(1);`,
		`let f=F;f?.();`, `let f=F;f?.("bad");`, `let f=1;f?.(1);`,
		`null?.(1);`, `let f:Callback=null;f?.(1,2);`,
		`let f:Callback=null;f?.(Missing);`, `let f=F;f?.field;`,
		`let f=F;f?.(1)(2);`, `let a=[F];a[1]?.(1);`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid optional call accepted: %s", body)
		}
	}
}

func TestCPPFrontendOptionalCallTraps(t *testing.T) {
	prefix := `type Callback=(x:int64)=>int64;function F(x:int64):int64{return x;}function Crash():int64{return 1/0;}function Bad():Callback{let x=Crash();return null;}`
	for _, body := range []string{
		`F?.(Crash());`, `Bad()?.(1);`, `let a:[1]Callback=[null];let i=1;a[i]?.(1);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`return 0;}`) })
	}
}
