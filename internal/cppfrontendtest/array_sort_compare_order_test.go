package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

// A value-based Go reference specifies the observable bottom-up comparison
// schedule without using the backend's index-buffer representation.
func mergeCompareReference(values []int64, compare func(int64, int64) int64) []int64 {
	runs := make([][]int64, len(values))
	for i, v := range values {
		runs[i] = []int64{v}
	}
	for len(runs) > 1 {
		var next [][]int64
		for i := 0; i < len(runs); i += 2 {
			if i+1 == len(runs) {
				next = append(next, runs[i])
				continue
			}
			left, right := runs[i], runs[i+1]
			var merged []int64
			for len(left) > 0 && len(right) > 0 {
				if compare(left[0], right[0]) <= 0 {
					merged = append(merged, left[0])
					left = left[1:]
				} else {
					merged = append(merged, right[0])
					right = right[1:]
				}
			}
			merged = append(merged, left...)
			merged = append(merged, right...)
			next = append(next, merged)
		}
		runs = next
	}
	if len(runs) == 0 {
		return nil
	}
	return runs[0]
}

const arraySortCompareNativeSource = `import cpp {Reset,Calls,Add} from "demo";
function Values(x:int64):[7]int64{const value=int64(Add(uint64(x),0));return [value,2,-1,value+1,0,value,7];}
function Compare(a:int64,b:int64):int64{
 const before=Calls();const mixed=Add(uint64(a),uint64(b));
 return (mixed+before)%uint64(3)==uint64(0)?0:(mixed+before)%uint64(2)==uint64(0)?-1:1;
}
function Callback():(a:int64,b:int64)=>int64{assert(Calls()==uint64(1));Add(0,0);return Compare;}
function Evaluate(x:int64):string{
 Reset();const sorted=toSorted(Values(x),Callback());
 let out="";for(const value of sorted){out+=formatInteger(value)+",";}
 return out+"|"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArraySortCompareOrdering(t *testing.T) {
	checkTemplateOutput(t, arraySortCompareNativeSource, func(x int64) string {
		calls := uint64(2) // source construction, then callback selection
		values := []int64{x, 2, -1, x + 1, 0, x, 7}
		ordered := mergeCompareReference(values, func(a, b int64) int64 {
			before := calls
			calls++
			mixed := uint64(a) + uint64(b) + before
			if mixed%3 == 0 {
				return 0
			}
			if mixed%2 == 0 {
				return -1
			}
			return 1
		})
		var out strings.Builder
		for _, value := range ordered {
			fmt.Fprintf(&out, "%d,", value)
		}
		fmt.Fprintf(&out, "|%d", calls)
		return out.String()
	}, true)
}

func TestCPPFrontendArraySortCompareCapacity(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{
let values=repeat(int64(0),4096);for(let i=0;i<4096;i++){values[i]=i;}
const reversed=toSorted(values,(a:int64,b:int64):int64=>1);
const same=toSorted(values,(a:int64,b:int64):int64=>-1);
for(let i=0;i<4096;i++){assert(reversed[i]==4095-i);assert(same[i]==i);assert(values[i]==i);}
const candidates:int64[5]=[1,2,3,4,5];const odd=toSorted(candidates,(a:int64,b:int64):int64=>1);assert(odd==[5,4,3,2,1]);
return x+reversed[0]+same[4095];
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 8190 })
}
