package cppfrontendtest

import (
	"fmt"
	"testing"
)

const arrayEqualitySource = `type Row=[2]int64;type Grid=[2]Row;
function Make(x:int64):Grid{return [[x,x+1],[x+2,x+3]];}
function Crash():Grid{let n=1/0;return Make(n);}
function Evaluate(x:int64):int64{
 let a=Make(x);let b=a;b[1][0]=x%3;
 const empty:[0]Row=[];const other:[0][2]int64=[];
 const flags=[true,false];let result=0;
 if(a==Make(x)){result+=1;}if(a===b){result+=2;}
 if(a!=b){result+=4;}if(a!==b){result+=8;}
 if(a[0]==[x,x+1]){result+=16;}
 if(empty===other&&flags===[true,false]){result+=32;}
 if(false&&a==Crash()){result+=64;}
 if(true||a!=Crash()){result+=128;}
 return result;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayEqualityDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayEqualitySource, func(x int64) int64 {
		makeGrid := func(x int64) [2][2]int64 { return [2][2]int64{{x, x + 1}, {x + 2, x + 3}} }
		a := makeGrid(x)
		b := a
		b[1][0] = x % 3
		var result int64
		if a == makeGrid(x) {
			result += 1
		}
		if a == b {
			result += 2
		}
		if a != b {
			result += 4
		}
		if a != b {
			result += 8
		}
		if a[0] == [2]int64{x, x + 1} {
			result += 16
		}
		if ([0][2]int64{}) == ([0][2]int64{}) && ([2]bool{true, false}) == ([2]bool{true, false}) {
			result += 32
		}
		return result + 128
	})
}

func arrayEqualityWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`type Row=[2]%s;
 function Evaluate(x:int64):int64{
 let a:Row=[%s(x),%s(x+1)];let b=a;b[1]=%s(x%%3);
 return (a==b?1:0)+(a!==b?2:0)+(a==a?4:0);
 }function result():int64{return Evaluate(5);}`, name, name, name, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		a := [2]T{T(x), T(x + 1)}
		b := a
		b[1] = T(x % 3)
		var result int64
		if a == b {
			result++
		}
		if a != b {
			result += 2
		}
		if a == a {
			result += 4
		}
		return result
	})
}

func TestCPPFrontendArrayEqualityWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { arrayEqualityWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { arrayEqualityWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { arrayEqualityWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { arrayEqualityWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { arrayEqualityWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { arrayEqualityWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { arrayEqualityWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { arrayEqualityWidth[uint64](t, "uint64") })
}

func TestCPPFrontendArrayEqualityRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, expression := range []string{
		`[1]==[1,2]`, `[[1]]==[1]`, `[true]==[1]`, `lhs==rhs`,
		`[1]==1`, `1==[1]`, `[1]<[2]`, `[1]>=[2]`, `[1]+[2]`, `[1]&&[2]`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{const lhs:int8[1]=[1];const rhs:int16[1]=[1];return (`+expression+`)?1:0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid comparison accepted: %s: %v", expression, err)
		}
	}
}

func TestCPPFrontendArrayEqualityTraps(t *testing.T) {
	for _, expression := range []string{`[int64(0),Crash()]==[int64(1),int64(2)]`, `[int64(0),int64(1)]!=[int64(2),Crash()]`} {
		t.Run(expression, func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{return (`+expression+`)?1:0;}`)
		})
	}
}
