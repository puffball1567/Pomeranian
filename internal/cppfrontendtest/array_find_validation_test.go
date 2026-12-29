package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendArrayFindRejections(t *testing.T) {
	for _, expression := range []string{
		`find()`, `find([1])`, `find([1],Predicate,0)`, `findLast(1,Predicate)`,
		`findOr([1],Predicate)`, `findLastOr([1],Predicate,0,0)`,
		`find([1],0)`, `find([1],(v:boolean):boolean=>v)`,
		`find([1],(v:int64,i:uint8):boolean=>true)`, `find([1],(v:int64):int64=>v)`,
		`findOr([1],Predicate,true)`, `findLastOr([uint8(1)],(v:uint8):boolean=>true,256)`,
		`findOr([[1]],(v:[1]int64):boolean=>true,[2,3])`,
		`findOr([{a:1}],(v:{a:int64}):boolean=>true,{b:1})`,
		`findOr([1],Predicate,Void())`, `find([],Predicate)`,
	} {
		out, diagnostic, err := invoke(t, buildFrontend(t), `function Predicate(v:int64):boolean{return true;}function Void():void{}function result():int64{const v=`+expression+`;return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("accepted %s", expression)
		}
	}
	for _, body := range []string{
		`let n=1;find([1],(v:int64):boolean=>v==n);`,
		`const n=1;findOr([1],(v:int64):boolean=>{n=2;return true;},0);`,
		`const values=[1];findLast([1],(v:int64):boolean=>{values[0]=v;return true;});`,
	} {
		out, diagnostic, err := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendArrayFindNormalStops(t *testing.T) {
	for _, body := range []string{
		`const nilPredicate:(v:int64)=>boolean=null;find([int64(1)],nilPredicate);`,
		`const nilPredicate:(v:int64)=>boolean=null;findLast([int64(1)],nilPredicate);`,
		`findOr([int64(1)],(v:int64):boolean=>true,Bad());`,
		`const empty:[0]int64=[];findLastOr(empty,(v:int64):boolean=>true,Bad());`,
		`find([Bad()],(v:int64):boolean=>true);`,
	} {
		checkCPPFrontendTrap(t, `function Bad():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
	}
}

func TestCPPFrontendArrayFindWidths(t *testing.T) {
	var source strings.Builder
	source.WriteString(`function Evaluate(x:int64):int64{let total:int64=0;`)
	for i, width := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		fmt.Fprintf(&source, `const a%d=[%s(x),%s(x+1),%s(x+2)];const f%d=find(a%d,(v:%s,i:int64):boolean=>i!=1);const l%d=findLast(a%d,(v:%s):boolean=>true);total+=int64(f%d.value)+int64(l%d.value)+int64(findOr(a%d,(v:%s):boolean=>false,0))+int64(findLastOr(a%d,(v:%s):boolean=>false,1));`, i, width, width, width, i, i, width, i, i, width, i, i, i, width, i, width)
	}
	source.WriteString(`const flag=find([false,true],(v:boolean):boolean=>true);assert(flag.ok&&!flag.value);return total;}function result():int64{return Evaluate(5);}`)
	checkScalarLoopDifferential(t, source.String(), func(x int64) int64 {
		var total int64
		for _, cast := range []func(int64) int64{func(v int64) int64 { return int64(int8(v)) }, func(v int64) int64 { return int64(uint8(v)) }, func(v int64) int64 { return int64(int16(v)) }, func(v int64) int64 { return int64(uint16(v)) }, func(v int64) int64 { return int64(int32(v)) }, func(v int64) int64 { return int64(uint32(v)) }, func(v int64) int64 { return v }, func(v int64) int64 { return int64(uint64(v)) }} {
			total += cast(x) + cast(x+2) + 1
		}
		return total
	})
}

func TestCPPFrontendArrayFindCallContexts(t *testing.T) {
	checkScalarLoopDifferential(t, `function Consume(a:[2]int64):void{find(a,(v:int64):boolean=>true);}
function Evaluate(x:int64):int64{
 const values=[x,x+1];Consume(values);const consume=(a:[2]int64):void=>findLast(a,(v:int64):boolean=>true);consume(values);
 let total=0;let i=0;for(findOr(values,(v:int64):boolean=>true,0);i<3;findLastOr(values,(v:int64):boolean=>true,0),i++){total+=i;}
 if(find(values,(v:int64):boolean=>true);true){total+=2;}
 switch(findLast(values,(v:int64):boolean=>true);1){default:total+=3;break;}
 return x+total;
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 8 })
}

func TestCPPFrontendArrayFindCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{arrayFindSource, false}, {arrayFindValues, false},
		{`function result():int64{const offset=1;const small:[2]uint8=[1,2];const selected=findLastOr(small,(v:uint8,i:int64):boolean=>i==offset,0);const matrix:int64[2][2]=[[1,2],[3,4]];const row=find(matrix,(v:int64[2]):boolean=>v[0]==offset);return int64(selected)+row.value[1];}`, false},
		{`function result():int64{const a=findOr([1],(v:int64):boolean=>true,false);return 0;}`, true},
		{`function result():int64{let n=1;const a=findLast([1],(v:int64):boolean=>v==n);return 0;}`, true},
	})
}

func TestCPPFrontendArrayFindLimits(t *testing.T) {
	for _, test := range []struct {
		expression string
		reject     bool
	}{
		{`find(repeat(int64(1),4096),(v:int64):boolean=>true)`, false},
		{`find(repeat([int64(1)],4096),(v:int64[1]):boolean=>true)`, false},
		{`findOr(repeat(int64(1),4096),(v:int64):boolean=>false,0)`, false},
		{`find(empty,(v:[4095]int64):boolean=>true)`, false},
		{`find(large,(v:[4096]int64):boolean=>true)`, true},
		{`findOr(large,(v:[4096]int64):boolean=>true,repeat(0,4096))`, false},
	} {
		out, diagnostic, err := invoke(t, buildFrontend(t), `function result():int64{const empty:[0][4095]int64=[];const large:[0][4096]int64=[];const selected=`+test.expression+`;return 0;}`)
		if test.reject {
			if err == nil || len(out) != 0 || diagnostic == "" {
				t.Fatalf("accepted %s", test.expression)
			}
		} else if err != nil || len(out) == 0 || diagnostic != "" {
			t.Fatalf("rejected %s: %v %s", test.expression, err, diagnostic)
		}
	}
}

func TestCPPFrontendArrayFindSingleEvaluation(t *testing.T) {
	for _, name := range []string{"find", "findLast", "findOr", "findLastOr"} {
		fallback := ""
		want := 1
		if name == "findOr" || name == "findLastOr" {
			fallback = ",Fallback()"
			want = 2
		}
		out, diagnostic, err := invoke(t, buildFrontend(t), `function Values():[2]int64{return [1,2];}function Fallback():int64{return 9;}function Predicate(v:int64):boolean{return true;}function result():int64{const selected=`+name+`(Values(),Predicate`+fallback+`);return 0;}`)
		if err != nil || strings.Count(string(out), `"op":"call"`) != want || strings.Count(string(out), `"op":"array-`+name+`"`) != 1 {
			t.Fatalf("%s: %v %s", name, err, diagnostic)
		}
	}
}
