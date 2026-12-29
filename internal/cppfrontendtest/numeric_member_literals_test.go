package cppfrontendtest

import "testing"

const numericMemberLiteralSource = `
function Step(this:int32):int64{return this+1;}
function Echo(this:int32,n:int64):int64{return this+n;}
function eWord(this:int32):int64{return this+2;}
function _tag(this:int32):int64{return this+3;}
function Evaluate(x:int64):int64{return 42.Step()+(-2).Step()+-2.Step()+0x2a.Echo(x)+1_000.Step()+2.eWord()+2._tag();}
function result():int64{return Evaluate(5);}`

func numericMemberLiteralOracle(x int64) int64 {
	step := func(v int64) int64 { return v + 1 }
	echo := func(v, n int64) int64 { return v + n }
	eWord := func(v int64) int64 { return v + 2 }
	tag := func(v int64) int64 { return v + 3 }
	return step(42) + step(-2) + step(-2) + echo(42, x) + step(1000) + eWord(2) + tag(2)
}

func TestCPPFrontendNumericMemberLiterals(t *testing.T) {
	checkScalarLoopDifferential(t, numericMemberLiteralSource, numericMemberLiteralOracle)
}

func TestCPPFrontendNumericMemberLiteralsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, numericMemberLiteralSource, numericMemberLiteralOracle)
}

func TestCPPFrontendNumericMemberLiteralsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{
		{numericMemberLiteralSource, false},
		{`function result():float64{return 1.e+2+2.E1+.5+1.;}`, false},
		{`function result():float64{return 1.e+;}`, true},
		{`function result():float64{return 1.e-;}`, true},
	}
	for _, source := range floatingPointRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
