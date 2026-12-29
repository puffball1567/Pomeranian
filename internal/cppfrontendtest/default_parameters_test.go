package cppfrontendtest

import "testing"

const defaultParametersSource = `function Step(x:int64,y:int64=x+3,z:int64=Twice(y)):int64{return x+y+z;}
function Twice(x:int64):int64{return x*2;}
function Evaluate(x:int64):int64{return Step(x)+Step(x,7)+Step(x,2,9);}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendDefaultParametersDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, defaultParametersSource, func(x int64) int64 {
		step := func(x, y, z int64) int64 { return x + y + z }
		y := x + 3
		return step(x, y, y*2) + step(x, 7, 14) + step(x, 2, 9)
	})
}

func TestCPPFrontendDefaultParametersRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function F(x:int64=1,y:int64):int64{return x+y;}function result():int64{return F(1,2);}`,
		`function F(x:int64=y,y:int64=2):int64{return x;}function result():int64{return F();}`,
		`function F(x:int64=x):int64{return x;}function result():int64{return F(2);}`,
		`function F(x:int64=missing):int64{return x;}function result():int64{return F(2);}`,
		`function F(x:uint8=256):uint8{return x;}function result():int64{return 0;}`,
		`function F(x:boolean="bad"):boolean{return x;}function result():int64{return 0;}`,
		`function F(x:int64,y:int64=2):int64{return x+y;}function result():int64{return F();}`,
		`function F(x:int64=1):int64{return x;}function result():int64{return F(1,2);}`,
		`function F(x:int64=1):int64{return x;}function result():int64{let F=2;return F();}`,
		`function F(x:int64=Hidden()):int64{let Hidden=1;return x;}function result():int64{return F();}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid default accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendDefaultParametersTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function F(x:int64=Crash()):int64{return x;}function Crash():int64{return 1/0;}function result():int64{return F();}`)
}
