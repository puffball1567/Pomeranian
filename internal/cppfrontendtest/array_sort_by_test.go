package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

const arraySortBySource = `type Row={score:int64,id:int64};
function Plus(v:int64):int64{return v+1;}
function Minus(v:int64):int64{return v-1;}
function Evaluate(x:int64):int64{
 const base=x%3;const rows:[4]Row=[{score:x,id:0},{score:2,id:1},{score:x,id:2},{score:x+1,id:3}];
 const key=(r:Row):int64=>r.score+base;
 let sorted=toSortedBy(rows,key);let total=0;
 for(const [i,r] of sorted.entries()){total=total*5+r.id;}
 const saved=sorted;sorted[0].id=99;assert(saved[0].id!=99);assert(rows[0].id==0);
 {const base=999;assert(toSortedBy(rows,key)==saved);}
 const ties=toSortedBy(rows,(r:Row):boolean=>true);assert(ties==rows);
 const reversed=toSortedBy(rows,(r:Row,i:int64):int64=>3-i);assert(reversed[0].id==3);assert(reversed[3].id==0);
 const words:{name:string,id:int64}[3]=[{name:"bb",id:0},{name:"a",id:1},{name:"a",id:2}];
 const names=toSortedBy(words,(r:{name:string,id:int64}):string=>r.name);
 assert(names[0].id==1);assert(names[1].id==2);assert(names[2].id==0);
 const pairs:int64[3][2]=[[2,0],[1,1],[2,2]];
 const nested=toSortedBy(pairs,(r:[2]int64):int64=>r[0]);assert(nested==[[1,1],[2,0],[2,2]]);
 const fns=toSortedBy([Plus,Minus],(f:(v:int64)=>int64):int64=>f(0));assert(fns[0](5)==4);
 const suffix="!";const text=toSortedBy(["\xff","a","\x00","\x80"],(s:string):string=>s+suffix);
 assert(text==["\x00","a","\x80","\xff"]);
 const empty:[0]int64=[];const nilkey:(v:int64)=>int64=null;assert(len(toSortedBy(empty,nilkey))==0);
 const singleton=toSortedBy([x],(v:int64):int64=>v+base);assert(singleton[0]==x);
 toSortedBy(rows,key);const consume=(a:[4]Row):void=>toSortedBy(a,(r:Row):int64=>r.id);consume(rows);
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySortByDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySortBySource, func(x int64) int64 {
		type row struct{ score, id int64 }
		a := [4]row{{x, 0}, {2, 1}, {x, 2}, {x + 1, 3}}
		base := x % 3
		sort.SliceStable(a[:], func(i, j int) bool { return a[i].score+base < a[j].score+base })
		var total int64
		for _, r := range a {
			total = total*5 + r.id
		}
		return total
	})
}

func TestCPPFrontendArraySortByWidths(t *testing.T) {
	for _, signed := range []bool{false, true} {
		for _, bits := range []uint{8, 16, 32, 64} {
			name := fmt.Sprintf("uint%d", bits)
			if signed {
				name = fmt.Sprintf("int%d", bits)
			}
			t.Run(name, func(t *testing.T) {
				source := fmt.Sprintf(`function Evaluate(x:int64):int64{const base=x;
 const input:int64[4]=[0,1,2,3];const a=toSortedBy(input,(v:int64):%s=>%s(base+v));
 return a[0]+a[1]*5+a[2]*25+a[3]*125;
}function result():int64{return Evaluate(5);}`, name, name)
				checkScalarLoopDifferential(t, source, func(x int64) int64 {
					a := [4]int64{0, 1, 2, 3}
					mask := ^uint64(0) >> (64 - bits)
					key := func(v int64) uint64 { return uint64(x+v) & mask }
					sort.SliceStable(a[:], func(i, j int) bool {
						l, r := key(a[i]), key(a[j])
						if signed {
							return int64(l<<(64-bits))>>(64-bits) < int64(r<<(64-bits))>>(64-bits)
						}
						return l < r
					})
					return a[0] + a[1]*5 + a[2]*25 + a[3]*125
				})
			})
		}
	}
}

func TestCPPFrontendArraySortByRejections(t *testing.T) {
	for _, body := range []string{
		`toSortedBy([1]);`, `toSortedBy([1],(v:int64):int64=>v,0);`, `toSortedBy(1,(v:int64):int64=>v);`,
		`toSortedBy([1],(v:uint8):int64=>0);`, `toSortedBy([1],(v:int64,i:uint8):int64=>v);`,
		`toSortedBy([1],(v:int64):[1]int64=>[v]);`, `toSortedBy([1],(v:int64):{key:int64}=>({key:v}));`,
		`toSortedBy([1],(v:int64):void=>assert(true));`,
		`let base=1;toSortedBy([1],(v:int64):int64=>v+base);`,
		`const a:[2]int64=toSortedBy([1],(v:int64):int64=>v);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid key sort: %s", body)
		}
	}
}

func TestCPPFrontendArraySortByEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Input():[2]int64{return [2,1];}
 function Key(v:int64):int64{return v;}
 function Callback():(v:int64)=>int64{return Key;}
 function result():int64{return toSortedBy(Input(),Callback())[0];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("source/callback duplicated: %v %s", e, d)
	}
}

func TestCPPFrontendArraySortByTraps(t *testing.T) {
	for _, body := range []string{
		`const cb:(v:int64)=>int64=null;toSortedBy([int64(1)],cb);`,
		`const values:int64[3]=[1,2,0];toSortedBy(values,(v:int64):int64=>10/v);`,
		`toSortedBy([int64(1)/0],(v:int64):int64=>v);`,
		`const empty:[0]int64=[];const cbs:[0](v:int64)=>int64=[];let i=0;toSortedBy(empty,cbs[i]);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArraySortByCapacity(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{let a=repeat(int64(0),4096);
 for(let i=0;i<4096;i++){a[i]=i;}const sorted=toSortedBy(a,(v:int64):int64=>-v);
 for(let i=0;i<4096;i++){assert(sorted[i]==4095-i);}assert(a[0]==0);return sorted[0]+x;
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 4095 })
}
