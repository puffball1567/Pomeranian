package cppfrontendtest

import (
	"strings"
	"testing"
)

const arraySpreadSource = `function Plus(v:int64):int64{return v+1;}
function concat(v:int64):int64{return v+99;}
function Copy(a:[2]int64):[2]int64{return [...a];}
function Evaluate(x:int64):int64{
 const source=[x,x+1];let a:int64[6]=[0,...source,x+2,...Copy(source)];
 assert(a==[0,x,x+1,x+2,x,x+1]);a[1]=7;assert(source[0]==x);
 const empty:[0]int64=[];assert([...empty,...source,...empty]==source);
 const zero:[0]int64=[...[]];assert(len(zero)==0);assert(len([...empty])==0);
 const narrow:[2]uint8=[7,8];const bytes:[4]uint8=[1,...narrow,9];assert(bytes[3]==uint8(9));
 const nested=[[x,x+1]];let rows=[...nested,[x+2,x+3],...nested];rows[0][0]=99;assert(nested[0][0]==x);assert(rows[2][0]==x);
 const records=[{value:x}];let copied=[...records,{value:x+1}];copied[0].value=9;assert(records[0].value==x);
 const functions=[Plus];const callbacks=[...functions,Plus];assert(callbacks[0](x)==x+1);
 const flags=[true,false];assert([false,...flags]==[false,true,false]);
 const words=["a","bb"];const suffix="!";assert(["",...words,suffix]==["","a","bb","!"]);
 const build=(v:int64):[3]int64=>[v,...source];const numbers:int64[2]=[1,2];const expanded=flatMap(numbers,build);
 const combined=[...[...source],...map(source,(v:int64):int64=>v+1)];
 const [first,...rest]=[...source,x+2];assert(first==x);assert(rest==[x+1,x+2]);
 let sum:int64=0;for(const v of [...source,3]){sum+=v;}
 return a[2]+a[3]+a[4]+a[5]+expanded[2]+expanded[5]+combined[3]+sum;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySpreadDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySpreadSource, func(x int64) int64 {
		source := [2]int64{x, x + 1}
		a := [6]int64{0, source[0], source[1], x + 2, source[0], source[1]}
		a[1] = 7
		expanded := [6]int64{1, x, x + 1, 2, x, x + 1}
		combined := [4]int64{x, x + 1, x + 1, x + 2}
		var sum int64
		for _, v := range [3]int64{x, x + 1, 3} {
			sum += v
		}
		return a[2] + a[3] + a[4] + a[5] + expanded[2] + expanded[5] + combined[3] + sum
	})
}

func TestCPPFrontendArraySpreadRejections(t *testing.T) {
	for _, body := range []string{
		`const a=[...1];`, `const a=[..."abc"];`, `const a=[...{value:1}];`, `const a=[...];`,
		`const a=[,...[1]];`, `const a=[...[]];`, `const a=[...[true],1];`, `const a:[3]int64=[...[1,2]];`,
		`const a:[1]uint8=[...[256]];`, `const a:[1]uint8=[...repeat(1,1)];`,
		`const a=[...[1]];a[0]=2;`, `const a=[...repeat(1,4096),2];`,
		`[...[1]];`, `const f=():void=>[...[1]];`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid spread accepted: %s", body)
		}
	}
}

func TestCPPFrontendArraySpreadSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Source():[2]int64{return [1,2];}
 function Value():int64{return 3;}function Empty():[0]int64{return [];}
 function result():int64{const a=[Value(),...Source(),Value(),...Empty()];return len(a);}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 4 {
		t.Fatalf("spread duplicated calls: %v %s", e, d)
	}
	if strings.Contains(string(out), "array-spread") || !strings.Contains(string(out), `"op":"array-concat"`) {
		t.Fatal("spread did not lower to checked concat")
	}
}

func TestCPPFrontendArraySpreadTraps(t *testing.T) {
	for _, body := range []string{
		`const a=[1,...[1/0]];`, `const a=[...[1],1/0];`,
		`const cb:()=>[0]int64=null;const a=[...cb(),1];`,
		`const values:[0][1]int64=[];let i=0;const a=[...values[i]];`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArraySpreadLimits(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{
 const a=[...repeat(x,2048),...repeat(x+1,2048)];return len(a)+a[0]+a[4095];
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return 4096 + x + (x + 1) })
	for _, count := range []int{64, 65} {
		items := strings.TrimSuffix(strings.Repeat("...values,", count), ",")
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const values=[1];const a=[`+items+`];return len(a);}`)
		if count == 64 && (e != nil || len(out) == 0) {
			t.Fatalf("64 segments rejected: %v %s", e, d)
		}
		if count == 65 && (e == nil || len(out) != 0 || d == "") {
			t.Fatal("65 segments accepted")
		}
	}
}
