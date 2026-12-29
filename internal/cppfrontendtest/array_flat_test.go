package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayFlatSource = `type Row={value:int64};
function Plus(v:int64):int64{return v+1;}
function Minus(v:int64):int64{return v-1;}
function Evaluate(x:int64):int64{
 const input=[[x,x+1],[x+2,x+3]];let plain=flat(input);
 assert(plain==[x,x+1,x+2,x+3]);plain[0]=99;assert(input[0][0]==x);
 const base=x;const expand=(v:int64,i:int64):[2]int64=>[v+base,v+i];
 const numbers:int64[2]=[1,2];const expanded=flatMap(numbers,expand);
 {const base=999;assert(flatMap(numbers,expand)==expanded);}
 const records=flatMap([x,x+1],(v:int64):[2]Row=>[{value:v},{value:v+1}]);
 let copied=records;copied[0].value=7;assert(records[0].value==x);
 const cube=[[[1,2],[3,4]],[[5,6],[7,8]]];const rows=flat(cube);
 assert(rows==[[1,2],[3,4],[5,6],[7,8]]);assert(flat(rows)==[1,2,3,4,5,6,7,8]);
 const narrow:[2][2]uint8=[[1,2],[3,4]];assert(flat(narrow)==[uint8(1),uint8(2),uint8(3),uint8(4)]);
 const flags=flat([[true,false],[false,true]]);assert(flags==[true,false,false,true]);
 const suffix="!";assert(flatMap(["a","b"],(s:string):[2]string=>[s,s+suffix])==["a","a!","b","b!"]);
 const functions=flat([[Plus,Minus],[Minus,Plus]]);assert(functions[2](5)==4);
 const callbacks=flatMap([Plus],(f:(v:int64)=>int64):[2](v:int64)=>int64=>[f,f]);assert(callbacks[1](5)==6);
 const empty:[0][2]int64=[];assert(len(flat(empty))==0);
 const zero:[2][0]int64=[[],[]];assert(len(flat(zero))==0);
 const values:[0]int64=[];const missing:(v:int64)=>[2]int64=null;assert(len(flatMap(values,missing))==0);
 assert(len(flatMap(numbers,(v:int64):[0]int64=>{assert(v>0);return [];}))==0);
 flat(input);flatMap(numbers,expand);
 const discard=(a:[2][2]int64):void=>flat(a);discard(input);
 let total=0;for(const value of expanded){total+=value;}for(const r of records){total+=r.value;}
 return total+plain[1]+plain[2]+plain[3];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayFlatDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayFlatSource, func(x int64) int64 {
		input := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		var plain [4]int64
		for i, row := range input {
			copy(plain[i*2:], row[:])
		}
		plain[0] = 99
		var total int64
		for i, v := range [2]int64{1, 2} {
			for _, n := range [2]int64{v + x, v + int64(i)} {
				total += n
			}
		}
		for _, v := range [2]int64{x, x + 1} {
			for _, n := range [2]int64{v, v + 1} {
				total += n
			}
		}
		return total + plain[1] + plain[2] + plain[3]
	})
}

func TestCPPFrontendArrayFlatRejections(t *testing.T) {
	for _, body := range []string{
		`flat();`, `flat([[1]],1,1);`, `flat(1);`, `flat([1,2]);`, `flat(["a","b"]);`,
		`flatMap([1]);`, `flatMap([1],(v:int64):int64=>v);`, `flatMap([1],(v:int64):void=>{});`,
		`flatMap([1],(v:uint8):[1]uint8=>[v]);`, `flatMap([1],(v:int64):[1]int64=>[v],0);`,
		`let base=1;flatMap([1],(v:int64):[1]int64=>[v+base]);`,
		`const a:[3]int64=flat([[1,2],[3,4]]);`, `const a:[2]uint8=flat([[1,2]]);`,
		`const a=flat([[1]]);a[0]=2;`, `flatMap(repeat(1,2049),(v:int64):[2]int64=>[v,v]);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid flattening accepted: %s", body)
		}
	}
}

func TestCPPFrontendArrayFlatEvaluation(t *testing.T) {
	for _, expression := range []string{`flat(Rows())`, `flatMap(Values(),Callback())`} {
		out, d, e := invoke(t, buildFrontend(t), `function Rows():[2][1]int64{return [[1],[2]];}
 function Values():[2]int64{return [1,2];}function Expand(v:int64):[1]int64{return [v];}
 function Callback():(v:int64)=>[1]int64{return Expand;}
 function result():int64{return len(`+expression+`);}`)
		want := 1
		if strings.HasPrefix(expression, "flatMap") {
			want = 2
		}
		if e != nil || strings.Count(string(out), `"op":"call"`) != want {
			t.Fatalf("input/callback duplicated: %v %s", e, d)
		}
	}
}

func TestCPPFrontendArrayFlatTraps(t *testing.T) {
	for _, body := range []string{
		`flat([[1],[1/0]]);`, `const cb:(v:int64)=>[0]int64=null;flatMap([int64(1)],cb);`,
		`const values:int64[2]=[1,0];flatMap(values,(v:int64):[0]int64=>{assert(v!=0);return [];});`,
		`const values:int64[2]=[1,0];flatMap(values,(v:int64):[1]int64=>[1/v]);`,
		`const empty:[0]int64=[];const cbs:[0](v:int64)=>[1]int64=[];let i=0;flatMap(empty,cbs[i]);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArrayFlatCapacity(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{
 const a=flat(repeat([x,x+1],2048));const b=flatMap(repeat(x,2048),(v:int64):[2]int64=>[v,v+1]);
 assert(a==b);return len(a)+a[0]+a[4095];
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return 4096 + x + (x + 1) })
}
