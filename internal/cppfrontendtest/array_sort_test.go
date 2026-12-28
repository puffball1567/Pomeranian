package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

const arraySortSource = `function Sorted(a:[5]int64):[5]int64{return toSorted(a);}
function Evaluate(x:int64):int64{
 const input:int64[5]=[x,2,-3,x+1,x];let ordered=Sorted(input);
 for(let i=1;i<len(ordered);i++){assert(ordered[i-1]<=ordered[i]);}
 assert(input[0]==x);assert(input[1]==2);assert(input[2]==-3);
 const descending=toReversed(toSorted(input));assert(descending[0]==ordered[4]);
 const saved=ordered;ordered[0]=99;assert(saved[0]<=saved[1]);
 const empty:[0]int64=toSorted([]);assert(len(empty)==0);
 const one=toSorted([x]);assert(one[0]==x);
 const flags=toSorted([true,false,true,false]);assert(!flags[0]);assert(!flags[1]);assert(flags[2]);assert(flags[3]);
 const narrow:[3]uint8=toSorted([255,0,10]);assert(narrow[0]==uint8(0));assert(narrow[2]==uint8(255));
 const bytes=toSorted(["\xff","a","","\x00","\x80","aa","a"]);
 assert(bytes==["","\x00","a","a","aa","\x80","\xff"]);
 toSorted(input);const consume=(a:[5]int64):void=>toSorted(a);consume(input);
 return saved[0]+saved[1]*3+saved[2]*5+saved[3]*7+saved[4]*11;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySortDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySortSource, func(x int64) int64 {
		a := [5]int64{x, 2, -3, x + 1, x}
		sort.Slice(a[:], func(i, j int) bool { return a[i] < a[j] })
		return a[0] + a[1]*3 + a[2]*5 + a[3]*7 + a[4]*11
	})
}

func TestCPPFrontendArraySortWidths(t *testing.T) {
	for _, signed := range []bool{false, true} {
		for _, bits := range []uint{8, 16, 32, 64} {
			name := fmt.Sprintf("uint%d", bits)
			if signed {
				name = fmt.Sprintf("int%d", bits)
			}
			t.Run(name, func(t *testing.T) {
				source := fmt.Sprintf(`function Evaluate(x:int64):int64{
 const a=toSorted([%s(x),%s(0),%s(1),%s(x+1)]);
 return int64(a[0])+int64(a[1])*3+int64(a[2])*5+int64(a[3])*7;
}function result():int64{return Evaluate(5);}`, name, name, name, name)
				checkScalarLoopDifferential(t, source, func(x int64) int64 {
					a := [4]uint64{uint64(x), 0, 1, uint64(x + 1)}
					mask := ^uint64(0) >> (64 - bits)
					for i := range a {
						a[i] &= mask
					}
					asSigned := func(v uint64) int64 { return int64(v<<(64-bits)) >> (64 - bits) }
					sort.Slice(a[:], func(i, j int) bool {
						if signed {
							return asSigned(a[i]) < asSigned(a[j])
						}
						return a[i] < a[j]
					})
					var total int64
					for i, weight := range []int64{1, 3, 5, 7} {
						v := int64(a[i])
						if signed {
							v = asSigned(a[i])
						}
						total += v * weight
					}
					return total
				})
			})
		}
	}
}

func TestCPPFrontendArraySortRejections(t *testing.T) {
	for _, body := range []string{
		`toSorted();`, `toSorted(1);`, `toSorted("abc");`, `toSorted([1],[2]);`,
		`toSorted([[1],[2]]);`, `toSorted([{value:1}]);`, `toSorted([(x:int64):int64=>x]);`,
		`const a:[2]uint8=toSorted([0,256]);`, `const a:[3]int64=toSorted([1,2]);`,
		`const a=toSorted([]);`, `const a=toSorted([1]);a[0]=2;`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid sort accepted: %s", body)
		}
	}
}

func TestCPPFrontendArraySortEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Input():[2]int64{return [2,1];}function result():int64{return toSorted(Input())[0];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 1 {
		t.Fatalf("source not evaluated once: %v %s", e, d)
	}
	checkCPPFrontendTrap(t, `function result():int64{toSorted([1,1/0]);return 0;}`)
	checkCPPFrontendTrap(t, `function result():int64{const empty:[0]int64=[];let i=0;toSorted([empty[i]]);return 0;}`)
}

func TestCPPFrontendArraySortCapacity(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{
 let a:[4096]int64=repeat(0,4096);for(let i=0;i<4096;i++){a[i]=4095-i;}
 const sorted=toSorted(a);for(let i=0;i<4096;i++){assert(sorted[i]==i);}
 assert(a[0]==4095);return sorted[0]+sorted[4095]+x;
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 4095 })
}
