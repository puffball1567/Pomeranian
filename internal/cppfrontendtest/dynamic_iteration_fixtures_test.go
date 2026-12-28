package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

func dynamicIterationSource() string {
	var out strings.Builder
	out.WriteString(dynamicCollectionSource())
	out.WriteString(`
function Join<T>(left:Array<T>,right:Array<T>):Array<T>{return concat(left,[],right,left);}
function UnusedConcat<T>(values:Array<T>):void{concat(values,[]);}
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&out, `
function Copy%[1]s(values:Array<%[1]s>):Array<%[1]s>{let result:Array<%[1]s> = [];for(const value of values){result=append(result,value);}return result;}
function Entries%[1]s(values:Array<%[1]s>,needle:%[1]s):Array<%[1]s>{let result:Array<%[1]s> = [];for(let [index,value] of values.entries()){index+=7;if(index%%2==0){continue;}value=needle;result=append(result,value);}return result;}
function Snapshot%[1]s(values:Array<%[1]s>,needle:%[1]s):Array<%[1]s>{let result:Array<%[1]s> = [];for(const value of values){values=append(values,needle);values=arrayWrite(values,0,needle).value;result=append(result,value);}return concat(result,values);}
function First%[1]s(values:Array<%[1]s>):Array<%[1]s>{for(const value of values){return [value];}return [];}
function Nested%[1]s(values:Array<%[1]s>):Array<%[1]s>{let result:Array<%[1]s> = [];outer:for(const [i,value] of values.entries()){for(const [j,other] of values.entries()){if(j==0){continue;}if(i>1){break outer;}if(j>2){continue outer;}result=append(result,other);}}return result;}
function Combined%[1]s(values:Array<%[1]s>,needle:%[1]s):Array<%[1]s>{const original=values;const joined=Join<%[1]s>(values,slice(values,-2));const changed=arrayWrite(joined,0,needle).value;return concat(joined,changed,original);}
`, f.name)
	}
	out.WriteString(dynamicIterationEffectsSource)
	out.WriteString(`function Wide():int64{const values:Array<int64> = [7];const joined=concat(`)
	out.WriteString(strings.TrimSuffix(strings.Repeat("values,", 64), ","))
	out.WriteString(`);let sum=0;for(const value of joined){sum+=value;}return joined.length*1000+sum;}`)
	return out.String()
}

const dynamicIterationEffectsSource = `
function Segment(count:Box<int64>):Array<int64>{boxWrite(count,boxRead(count)+1);return [boxRead(count)];}
function DropSegment(count:Box<int64>):Array<int64>{let taken=count;return [boxRead(taken)+10];}
function ConcatOrder():int64{let count:Box<int64>=box(0);const values=concat(Segment(count),Segment(count),DropSegment(count));let sum=0;for(const value of values){sum+=value;}return sum*100+values.length;}
function RangeSource(count:Box<int64>):Array<int64>{boxWrite(count,boxRead(count)+1);return [3,4];}
function RangeOnce():int64{let count:Box<int64>=box(0);let sum=0;for(const value of RangeSource(count)){sum+=value;}for(const [i,value] of RangeSource(count).entries()){sum+=i+value;}return boxRead(count)*100+sum;}
function LiteralConcat():Array<int64>{return concat([], [1,2], []);}
`

// Each iteration source is explicitly copied. Go's shared slice capacity is
// not used to model independently owned source arrays.
func dynamicIterationExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		needle := f.find(row.seed, row.missing)
		var copied, entries, history, nested []collectionValue
		for _, value := range append([]collectionValue(nil), values...) {
			copied = append(copied, value)
		}
		for i := range append([]collectionValue(nil), values...) {
			index := int64(i) + 7
			if index%2 == 0 {
				continue
			}
			entries = append(entries, needle)
		}
		working := append([]collectionValue(nil), values...)
		for _, value := range append([]collectionValue(nil), values...) {
			working = append(append([]collectionValue(nil), working...), needle)
			working[0] = needle
			history = append(history, value)
		}
		snapshot := append(append([]collectionValue(nil), history...), working...)
		var first []collectionValue
		for _, value := range append([]collectionValue(nil), values...) {
			first = append(first, value)
			break
		}
	outer:
		for i := range append([]collectionValue(nil), values...) {
			for j, value := range append([]collectionValue(nil), values...) {
				if j == 0 {
					continue
				}
				if i > 1 {
					break outer
				}
				if j > 2 {
					continue outer
				}
				nested = append(nested, value)
			}
		}
		joined := append([]collectionValue(nil), values...)
		joined = append(joined, collectionSlice(values, -2, math.MaxInt64)...)
		joined = append(joined, values...)
		changed := append([]collectionValue(nil), joined...)
		if len(changed) != 0 {
			changed[0] = needle
		}
		combined := append(append([]collectionValue(nil), joined...), changed...)
		combined = append(combined, values...)
		for _, v := range [][]collectionValue{copied, entries, snapshot, first, nested, combined, values} {
			writeCollection(&out, v)
		}
	}
	order, once, wide := dynamicIterationEffectExpected()
	fmt.Fprintln(&out, order, once, wide, 2)
	return out.String()
}

func dynamicIterationEffectExpected() (int64, int64, int64) {
	var count int64
	segment := func() []int64 { count++; return []int64{count} }
	left, right := segment(), segment()
	last := []int64{count + 10}
	joined := append(append(append([]int64(nil), left...), right...), last...)
	var sum int64
	for _, value := range joined {
		sum += value
	}
	order := sum*100 + int64(len(joined))
	count = 0
	sum = 0
	source := func() []int64 { count++; return []int64{3, 4} }
	for _, value := range source() {
		sum += value
	}
	for i, value := range source() {
		sum += int64(i) + value
	}
	once := count*100 + sum
	var wide []int64
	for i := 0; i < 64; i++ {
		wide = append(wide, 7)
	}
	sum = 0
	for _, value := range wide {
		sum += value
	}
	return order, once, int64(len(wide))*1000 + sum
}
