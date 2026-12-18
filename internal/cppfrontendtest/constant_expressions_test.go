package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

type constantExpressionCase struct {
	typ, expression string
	want            int64
}

// These are ordinary typed Go operations, evaluated on runtime parameters so
// their overflow behavior is not replaced by Go's untyped constant rules.
func constantIntegerCases[T ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64](typ string, a, b T) []constantExpressionCase {
	left, right := fmt.Sprintf("%s(%d)", typ, a), fmt.Sprintf("%s(%d)", typ, b)
	// A count of 65 discards every input bit at all supported widths.
	// Arithmetic right shifts extend the sign of a negative input.
	var signFill int64
	if a < 0 {
		signFill = -1
	}
	result := []constantExpressionCase{
		{typ, left + "+" + right, int64(a + b)},
		{typ, left + "-" + right, int64(a - b)},
		{typ, left + "*" + right, int64(a * b)},
		{typ, left + "/" + right, int64(a / b)},
		{typ, left + "%" + right, int64(a % b)},
		{typ, left + "<<1", int64(a << 1)},
		{typ, left + ">>1", int64(a >> 1)},
		{typ, left + "<<65", 0},
		{typ, left + ">>65", signFill},
		{typ, "~" + left, int64(^a)},
		{typ, left + "&" + right, int64(a & b)},
		{typ, left + "|" + right, int64(a | b)},
		{typ, left + "^" + right, int64(a ^ b)},
		{typ, "-" + left, int64(-a)},
	}
	for _, comparison := range []struct {
		op   string
		want bool
	}{{"<", a < b}, {"<=", a <= b}, {">", a > b}, {">=", a >= b}, {"==", a == b}, {"!=", a != b}} {
		value := int64(0)
		if comparison.want {
			value = 1
		}
		result = append(result, constantExpressionCase{"boolean", left + comparison.op + right, value})
	}
	return result
}

func constantExpressionProgram() (string, []constantExpressionCase) {
	cases := constantIntegerCases("int8", int8(-128), int8(-1))
	cases = append(cases, constantIntegerCases("int16", int16(-32768), int16(-1))...)
	cases = append(cases, constantIntegerCases("int32", int32(-2147483648), int32(-1))...)
	cases = append(cases, constantIntegerCases("int64", int64(-9223372036854775808), int64(-1))...)
	cases = append(cases, constantIntegerCases("uint8", uint8(255), uint8(3))...)
	cases = append(cases, constantIntegerCases("uint16", uint16(65535), uint16(3))...)
	cases = append(cases, constantIntegerCases("uint32", uint32(4294967295), uint32(3))...)
	cases = append(cases, constantIntegerCases("uint64", uint64(18446744073709551615), uint64(3))...)
	cases = append(cases,
		constantExpressionCase{"int64", "int64(int8(-7))", -7},
		constantExpressionCase{"uint64", "uint64(int8(-7))", -7},
		constantExpressionCase{"int8", "int8(uint64(255))", -1},
		constantExpressionCase{"int64", "false?1/ZERO:FORWARD*2", 42},
		constantExpressionCase{"boolean", "true||(1/ZERO==0)", 1},
		constantExpressionCase{"boolean", "false&&(1/ZERO==0)", 0},
		constantExpressionCase{"boolean", "!(FORWARD<0)", 1},
		constantExpressionCase{"int64", "+FORWARD", 21},
		constantExpressionCase{"int64", "FORWARD_ALIAS+FORWARD", 42},
	)
	a, b := int64(-7), int64(3)
	narrow, one := int8(127), int8(1)
	top := uint64(1)
	top <<= 63
	cases = append(cases,
		constantExpressionCase{"int64", "-7/3", a / b},
		constantExpressionCase{"int64", "-7%3", a % b},
		constantExpressionCase{"int64", "7/-3", (-a) / (-b)},
		constantExpressionCase{"int64", "7%-3", (-a) % (-b)},
		constantExpressionCase{"int64", "-7/-3", a / (-b)},
		constantExpressionCase{"int64", "-7%-3", a % (-b)},
		constantExpressionCase{"int8", "int8(-7)>>1", int64(int8(a) >> 1)},
		constantExpressionCase{"int8", "int8(127)+int8(1)", int64(narrow + one)},
		constantExpressionCase{"uint64", "uint64(1)<<63", int64(top)},
		constantExpressionCase{"boolean", "int8(-1)==int8(-1)", 1},
		constantExpressionCase{"boolean", "int8(-1)<=int8(-1)", 1},
		constantExpressionCase{"boolean", "int8(-1)>=int8(-1)", 1},
		constantExpressionCase{"int64", "true?FORWARD:1/ZERO", 21},
		constantExpressionCase{"boolean", "true&&false", 0},
		constantExpressionCase{"boolean", "false||true", 1},
	)
	var source strings.Builder
	source.WriteString("function Evaluate(x:int64):int64{switch(x){")
	for index, test := range cases {
		value := fmt.Sprintf("int64(C%d)", index)
		if test.typ == "boolean" {
			value = fmt.Sprintf("C%d?1:0", index)
		}
		fmt.Fprintf(&source, "case %d:return %s;", index-85, value)
	}
	source.WriteString("default:return 123;}}")
	for index, test := range cases {
		fmt.Fprintf(&source, "const C%d:%s=%s;", index, test.typ, test.expression)
	}
	source.WriteString("const FORWARD_ALIAS:int64=FORWARD;const ZERO:int64=0;const FORWARD:int64=21;function result():int64{staticAssert(FORWARD==21);return Evaluate(0);}")
	return source.String(), cases
}

func TestCPPFrontendConstantExpressionsDifferential(t *testing.T) {
	source, cases := constantExpressionProgram()
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		if x < -85 || x >= int64(len(cases))-85 {
			return 123
		}
		return cases[x+85].want
	})
}

func TestCPPFrontendConstantExpressionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`const A:int64=A;`,
		`const A:int64=B+1;const B:int64=A+1;`,
		`const A:int64=false?A:1;`,
		`const A:int64=UNKNOWN+1;`,
		`const A:int64=1/0;`,
		`const A:int64=1%0;`,
		`const A:int64=1<<-1;`,
		`const A:boolean=false?1:true;`,
		`const A:uint8=1;const B:int64=A+int64(2);`,
		`const A:int64=true?1:F();function F():int64{return 2;}`,
		`const A:int64=sizeOf<int64>();`,
		`const A:int64=len([true,1]);`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid constant accepted: %s (%v %s)", source, err, diagnostic)
		}
	}
}

func TestCPPFrontendConstantDependencyChain(t *testing.T) {
	var source strings.Builder
	for index := 0; index < 2000; index++ {
		fmt.Fprintf(&source, "const C%d:int64=C%d+1;", index, index+1)
	}
	source.WriteString("const C2000:int64=0;function result():int64{return C0;}")
	encoded, diagnostic, err := invoke(t, buildFrontend(t), source.String())
	if err != nil {
		t.Fatalf("long constant chain: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Functions) != 1 || len(module.Functions[0].Body) != 1 || module.Functions[0].Body[0].Value.Value != "2000" {
		t.Fatal("constant chain did not fold into one scalar literal")
	}
}

func TestCPPFrontendConstantExpressionsCompilerMemory(t *testing.T) {
	source, _ := constantExpressionProgram()
	checkFrontendCompilerMemory(t, source)
}
