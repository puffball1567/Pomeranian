package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

const integerOperatorsSource = `function Evaluate(x:int64):int64 {
 let a=x;
 a/=3;a%=7;a|=32;a&=63;a^=21;a<<=2;a>>=1;
 return a^~x;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendIntegerOperatorsDifferential(t *testing.T) {
	// Batch all columns in a single executable per build mode.
	operations := []struct{ name, expression string }{
		{"Division", "x/3"},
		{"Remainder", "x%3"},
		// The minimum value divided by -1 is undefined in C++; guard it.
		{"DivisionMinimum", "x==-9223372036854775807-1?x:x/-1"},
		{"RemainderMinimum", "x==-9223372036854775807-1?0:x%-1"},
		{"AndBits", "x&85"},
		{"OrBits", "x|85"},
		{"XorBits", "x^85"},
		{"Complement", "~x"},
		// Counts are masked below the width; larger counts are undefined.
		{"ShiftLeft", "x<<(x&63)"},
		{"ShiftRight", "x>>(x&63)"},
		{"Precedence", "x|6^3&7<<1+1"},
	}
	var source strings.Builder
	names := make([]string, 0, len(operations)+1)
	for _, op := range operations {
		names = append(names, op.name)
		fmt.Fprintf(&source, "function %s(x: int64_t): int64_t { return %s; }\n", op.name, op.expression)
	}
	source.WriteString(integerOperatorsSource)
	names = append(names, "Evaluate")
	values := []int64{math.MinInt64, math.MaxInt64}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	checkIntegerMatrix(t, source.String(), "testdata/integer_operators/reference.cpp", names, values)
}

func TestCPPFrontendIntegerOperatorRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`return 1>>>2;`, `const x=3;x/=2;return x;`,
		// Constant counts that are negative or not less than the promoted
		// width are undefined in C++ ([expr.shift]/1).
		`let x:int64=3;return x<<-1;`, `let x:int64=3;return x>>64;`,
		`let x:uint8=3;return x<<32;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid operator accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendIntegerTraps(t *testing.T) {
	// Operations that are undefined in C++ stop the program when their
	// operands are only known at run time: a zero divisor, the minimum value
	// divided by -1, and a shift count that is negative or not less than the
	// promoted width. Constant forms are rejected instead (see
	// TestCPPFrontendIntegerOperatorRejections).
	for _, body := range []string{
		"let x:int64=3;return x/0;", "let x:int64=3;return x%0;",
		"let x:int32=-2147483647-1;let d:int32=-1;return x/d;",
		"let x:int64=-9223372036854775807-1;let d:int64=-1;return x%d;",
		"let x:int64=3;let n:int64=-1;return x<<n;",
		"let x:int64=3;let n:int64=64;return x>>n;",
		"let x:int32=3;let n:uint8=32;return x<<n;",
		"let x:uint8=3;let n:int32=32;return x<<n;",
		"let a:[1]uint8=[3];let n:int32=40;a[0]<<=n;return int64(a[0]);",
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"}")
		})
	}
}
