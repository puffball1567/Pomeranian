package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendArraySpliceRejections(t *testing.T) {
	for _, expression := range []string{
		`toSpliced()`, `toSpliced([1],0)`, `toSpliced(1,0,0)`, `toSpliced([1],true,0)`, `toSpliced([1],0,true)`,
		`toSpliced([1],-1,0)`, `toSpliced([1],0,-1)`, `toSpliced([1],2,0)`, `toSpliced([1],1,1)`, `toSpliced([1],0,2)`,
		`toSpliced([1],x,0)`, `toSpliced([1],0,x)`, `toSpliced([1],Start(),0)`, `toSpliced([1],0,Start())`,
		`toSpliced([1],0,1,true)`, `toSpliced([uint8(1)],0,1,256)`, `toSpliced([[1]],0,1,[2,3])`, `toSpliced([{x:1}],0,1,{y:1})`,
		`toSpliced([],0,0,1)`, `toSpliced([1],0,0,...[2])`, `toSpliced([1],0,0,Void())`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function Start():int64{return 0;}function Void():void{}function Evaluate(x:int64):int64{const v=`+expression+`;return 0;}function result():int64{return Evaluate(0);}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expression)
		}
	}
}

func TestCPPFrontendArraySpliceLimits(t *testing.T) {
	for _, test := range []struct {
		expression string
		reject     bool
	}{
		{`toSpliced(repeat(1,4096),4096,0)`, false},
		{`toSpliced(repeat(1,4096),0,1,2)`, false},
		{`toSpliced(repeat(1,4096),4096,0,2)`, true},
		{`toSpliced(repeat([1,2],2048),0,0,[3,4])`, true},
		{`toSpliced([1],0,0,` + strings.Repeat("1,", 63) + `1)`, false},
		{`toSpliced([1],0,0,` + strings.Repeat("1,", 64) + `1)`, true},
		{`toSpliced([1],uint64(18446744073709551615),0)`, true},
		{`toSpliced([1],0,uint64(18446744073709551615))`, true},
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const a=`+test.expression+`;return len(a);}`)
		if test.reject {
			if e == nil || len(out) != 0 || d == "" {
				t.Fatalf("accepted %s", test.expression)
			}
		} else if e != nil || d != "" || len(out) == 0 {
			t.Fatalf("rejected %s: %v %s", test.expression, e, d)
		}
	}
}

func TestCPPFrontendArraySpliceSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Values():[2]int64{return [1,2];}function Insert():int64{return 3;}function result():int64{const a=toSpliced(Values(),1,1,Insert(),Insert());return a[0];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 || strings.Count(string(out), `"op":"array-splice"`) != 1 {
		t.Fatalf("%v %s", e, d)
	}
}

func TestCPPFrontendArraySpliceNormalStops(t *testing.T) {
	for _, body := range []string{
		`const a=toSpliced([Bad()],0,1);`, `toSpliced([Bad()],0,1);`,
		`const empty:[0]int64=[];const a=toSpliced(empty,0,0,Bad());`,
		`const a=toSpliced([int64(1)],0,1,2,Bad());`,
	} {
		checkCPPFrontendTrap(t, `function Bad():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
	}
}

func TestCPPFrontendArraySpliceWidths(t *testing.T) {
	var source strings.Builder
	source.WriteString(`function Evaluate(x:int64):int64{let total:int64=0;`)
	for i, width := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		fmt.Fprintf(&source, `const a%d=toSpliced([%s(x),%s(0)],1,1,%s(x+1),%s(x+2));total+=int64(a%d[0])+int64(a%d[1])+int64(a%d[2]);`, i, width, width, width, width, i, i, i)
	}
	source.WriteString(`const flags=toSpliced([true,false],0,1,x<0,x==0);return total+(flags[0]?1:0)+(flags[1]?2:0);}function result():int64{return Evaluate(5);}`)
	checkScalarLoopDifferential(t, source.String(), func(x int64) int64 {
		var total int64
		for _, cast := range []func(int64) int64{func(v int64) int64 { return int64(int8(v)) }, func(v int64) int64 { return int64(uint8(v)) }, func(v int64) int64 { return int64(int16(v)) }, func(v int64) int64 { return int64(uint16(v)) }, func(v int64) int64 { return int64(int32(v)) }, func(v int64) int64 { return int64(uint32(v)) }, func(v int64) int64 { return v }, func(v int64) int64 { return int64(uint64(v)) }} {
			total += cast(x) + cast(x+1) + cast(x+2)
		}
		if x < 0 {
			total++
		}
		if x == 0 {
			total += 2
		}
		return total
	})
}

func TestCPPFrontendArraySpliceCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{arraySpliceSource, false}, {arraySpliceStrings, false}, {arraySpliceConstants, false},
		{`function result():int64{return len(toSpliced([1],1,1));}`, true},
		{`const a:[1]int64=toSpliced([1],0,1,true);function result():int64{return 0;}`, true},
	})
}
