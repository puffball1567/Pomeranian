package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendConstantAggregatesRejections(t *testing.T) {
	for _, source := range []string{
		`const A:int64[2]=[1];`, `const A:uint8[1]=[256];`, `const A:int64[1]=["wrong"];`,
		`const A:{a:int64}={b:1};`, `const A:{a:uint8}={a:256};`, `const A:{a:int64}={a:1,a:2};`,
		`const A:int64=({a:1}).missing;`, `const A:int64=[1][-1];`,
		`const N:int64=2;const A:int64=[1][N+1];`, `const A:int64=[][0];`,
		`const A:int64[1]=withElement([1],uint64(18446744073709551615),0);`,
		`const A:int64[1]=slice([1],1,0);`, `const A:int64[1]=repeat(1,4097);`,
		`const A:[2]{a:int64}=toSorted([{a:1},{a:2}]);`,
		`const A:int64[1]=toSorted([1],(a:int64,b:int64):boolean=>a<b);`,
		`const A:int64[1]=map([1],(v:int64):int64=>v);`,
		`const A:int64[1]=F();function F():int64[1]{return [1];}`,
		`const A:int64[1]=repeat(1,1);function repeat(a:int64,b:int64):int64[1]{return [a];}`,
		`const A:int64[1]=[B];const B:int64=A[0];`,
		`const A:int64[1]=false?A:[1];`, `const A:int64[1]=false?[UNKNOWN]:[1];`,
		`const A:int64[1]=false?["wrong"]:[1];`,
		`const A:[1](x:int64)=>int64=[F];function F(x:int64):int64{return x;}`,
		`const A:{f:(x:int64)=>int64}={f:F};function F(x:int64):int64{return x;}`,
		`const A:int64[1]=[1];function Change():void{A[0]=2;}`,
		`const A:{a:int64}={a:1};function Change():void{A.a=2;}`,
		`export const A:int64[1]=[1];`,
		`const N:int64=2;const A:int64[N]=[1];`,
		`type A=int64[N];const N:int64=2;const V:A=[1];`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid constant accepted: %s", source)
		}
	}
}

func TestCPPFrontendConstantAggregatesLimits(t *testing.T) {
	for _, source := range []string{
		`const A:int64[4096]=repeat(7,4096);function result():int64{return A[4095];}`,
		`const S:string="` + strings.Repeat("a", 32768) + `";const A:string[2]=repeat(S,2);function result():int64{return len(A[1]);}`,
	} {
		if _, d, err := invoke(t, buildFrontend(t), source); err != nil {
			t.Fatalf("limit: %v %s", err, d)
		}
	}
	for _, source := range []string{
		`const S:string="` + strings.Repeat("a", 32769) + `";const A:string[2]=repeat(S,2);`,
		`const S:string="` + strings.Repeat("a", 32769) + `";const A:{x:string;y:string}={x:S,y:S};`,
		`const S:string="` + strings.Repeat("a", 32769) + `";const A:string[1]=slice(repeat(S,2),0,1);`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(d, "65536") {
			t.Fatalf("aggregate byte cap: %v %s", err, d)
		}
	}
	var chain strings.Builder
	chain.WriteString(`type Item={value:int64};const A0:[1]Item=[{value:7}];`)
	for i := 1; i <= 256; i++ {
		fmt.Fprintf(&chain, "const A%d:[1]Item=A%d;", i, i-1)
	}
	chain.WriteString(`function result():int64{return A256[0].value;}`)
	if _, d, err := invoke(t, buildFrontend(t), chain.String()); err != nil {
		t.Fatalf("dependency chain: %v %s", err, d)
	}
}

func TestCPPFrontendConstantAggregatesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{templateSource(aggregateConstantsFixture), false},
		{`const A:int64[1]=[B];const B:int64=A[0];function result():int64{return 0;}`, true},
		{`const N:int64=9;const A:int64[1]=withElement([1],N+1,0);function result():int64{return 0;}`, true},
		{`const S:string="` + strings.Repeat("x", 32769) + `";const A:string[2]=repeat(S,2);function result():int64{return 0;}`, true},
	})
}

func TestCPPFrontendConstantAggregatesNodeBudget(t *testing.T) {
	// Sixteen nodes per item: eight array wrappers, seven records and a scalar.
	// Both outer lengths satisfy the ordinary 4096-storage-unit type limit.
	var prefix strings.Builder
	expression := "7"
	for i := 0; i < 8; i++ {
		expression = "repeat(" + expression + ",1)"
	}
	fmt.Fprintf(&prefix, "type T0=%sint64;const C0:T0=%s;", strings.Repeat("[1]", 8), expression)
	for i := 1; i <= 7; i++ {
		fmt.Fprintf(&prefix, "type T%d={p:T%d};const C%d:T%d={p:C%d};", i, i-1, i, i, i-1)
	}
	for _, count := range []int{4095, 4096} {
		source := prefix.String() + fmt.Sprintf("const DATA:[%d]T7=repeat(C7,%d);const SIZE:int64=len(DATA);function result():int64{return SIZE;}", count, count)
		out, d, err := invoke(t, buildFrontend(t), source)
		if count == 4095 {
			if err != nil {
				t.Fatalf("65521-node aggregate: %v %s", err, d)
			}
		} else if err == nil || len(out) != 0 || !strings.Contains(d, "65536 value nodes") {
			t.Fatalf("65537-node aggregate: %v %s", err, d)
		}
	}
}
