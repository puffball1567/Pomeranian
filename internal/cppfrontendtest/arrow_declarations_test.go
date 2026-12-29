package cppfrontendtest

import "testing"

const arrowDeclarationsSource = `const Adjust=(x:int64,y:int64=x+3):int64=>x+y;
const Predicate=(x:int64):boolean=>x<0;
const Evaluate=(x:int64):int64=>{
 const value=Adjust(x);
 return Predicate(x)?Adjust(value,7):Twice(value);
};
function Twice(x:int64):int64{return x*2;}
const result=():int64=>Evaluate(5);`

func TestCPPFrontendArrowDeclarationsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrowDeclarationsSource, func(x int64) int64 {
		adjust := func(x, y int64) int64 { return x + y }
		value := adjust(x, x+3)
		if x < 0 {
			return adjust(value, 7)
		}
		return value * 2
	})
}

func TestCPPFrontendArrowDeclarationsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`let result=():int64=>1;`, `const result=()=>1;`,
		`const result=():int64=>"text";`, `const result=():int64=>{};`,
		`const F=(x):int64=>x;function result():int64{return F(1);}`,
		`const result=():int64=>missing;`,
		`const F=():int64=>1;function F():int64{return 2;}function result():int64{return F();}`,
		`const F=():int64=>1;function result():int64{F=2;return F();}`,
		`function result():int64{let value=1;const F=():int64=>value;return F();}`,
		`const F=():int64=>1;function result():int64{let x=F;return x;}`,
		`const F=():void=>1;function result():int64{return 0;}`,
		`const F=(x:int64=1,y:int64):int64=>x+y;function result():int64{return F(1,2);}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid arrow accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendArrowDeclarationTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `const Crash=():int64=>1/0;const result=():int64=>Crash();`)
}
