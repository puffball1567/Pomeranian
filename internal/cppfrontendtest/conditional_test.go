package cppfrontendtest

import (
	"strings"
	"testing"
)

const conditionalSource = `function Evaluate(x:int64):int64 {
 const negative=x<0;
 let v=negative ? x+7 : x*3;
 v+=x==0 ? 9 : negative ? -2 : 2;
 const flag=negative ? x<-50 : x>50;
 return Combine(flag ? v : x, x<0 || x==0 ? 3 : 5);
}
function Combine(a:int64,b:int64):int64{return a+b;}
function result():int64{return Evaluate(5);}`

func conditionalOracle(x int64) int64 {
	negative := x < 0
	var v int64
	if negative {
		v = x + 7
	} else {
		v = x * 3
	}
	if x == 0 {
		v += 9
	} else if negative {
		v -= 2
	} else {
		v += 2
	}
	var flag bool
	if negative {
		flag = x < -50
	} else {
		flag = x > 50
	}
	if !flag {
		v = x
	}
	if x <= 0 {
		return v + 3
	}
	return v + 5
}

func TestCPPFrontendConditionalDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, conditionalSource, conditionalOracle)
}

func TestCPPFrontendConditionalRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, expr := range []string{
		`1 ? 2 : 3`, `true ? 2 : "wrong"`, `false ? "wrong" : 3`,
		`true ? : 3`, `true ? 2`, `true : 2`, `true ? 2 :`,
		`true ? 2 : missing`, `true ? 2 : Void()`, `true ? Void() : Void()`,
		`true ? 2 : 18446744073709551616`, `true ? "a" : "b"`,
		strings.Repeat("false ? 1 : ", 140) + "0",
	} {
		source := "function result():int64{return " + expr + ";}function Void():void{}"
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid conditional accepted: %s: %v", expr, err)
		}
	}
}

func TestCPPFrontendConditionalTraps(t *testing.T) {
	for _, expr := range []string{`true ? Crash() : 1`, `false ? 1 : Crash()`, `(Crash()==0) ? 1 : 2`} {
		t.Run(expr, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{return "+expr+";}function Crash():int64{return 1/0;}")
		})
	}
}
