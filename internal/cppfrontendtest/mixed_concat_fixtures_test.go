package cppfrontendtest

import (
	"fmt"
	"strings"
)

const mixedConcatResult = `{arrays:[11]Array<T>,nested:Array<Array<T>>,packets:Array<{data:Array<T>,tag:T}>}`
const mixedConcatCore = `
export function Join<T extends comparable>(left:[2]T,middle:Array<T>,right:[1]T):Array<T>{return concat(left,middle,right);}
export function Observe<T extends comparable>(a:T,b:T):` + mixedConcatResult + `{
 let left:[2]T=[a,b];const middle:Array<T>=[b,a];const right:[1]T=[a];const zero:[0]T=[];const empty:Array<T>=[];
 const joined=Join(left,middle,right);left[0]=b;
 const spread:Array<T>=[...left,...middle,...right];const fixedSpread:Array<T>=[...right,...zero];
 const fixedRows:[1]Array<T>=[middle];const rows:Array<Array<T>>=[empty,middle];const nested=concat(fixedRows,rows,fixedRows);
 let packet:{data:Array<T>,tag:T}={data:middle,tag:a};const fixedPackets=[packet];const packets:Array<{data:Array<T>,tag:T}>=[packet];
 const combined=concat(fixedPackets,packets,fixedPackets);packet.data=arrayWrite(packet.data,0,a).value;packet.tag=b;
 return {arrays:[joined,concat(middle,left),concat(zero,middle,zero),concat(left,empty,right),concat(empty,zero),concat([b],middle,[a]),concat(middle,[],[b]),arrayWrite(joined,0,b).value,joined,spread,fixedSpread],nested:nested,packets:combined};
}
`

func mixedConcatFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64):%s{const a:%s=%s;const b:%s=%s;return API.Observe(a,b);}`, f.name, strings.ReplaceAll(mixedConcatResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	main.WriteString(`function result():int64{const fixed:int64[1]=[20];const tail:Array<int64>=[22];const values=concat(fixed,tail);return arrayRead(values,0).value+arrayRead(values,1).value;}`)
	return map[string]string{"core.kirsrc": mixedConcatCore, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}

// Go slices are copied explicitly to model independent value storage.
func handwrittenMixedConcat[T any](parts ...[]T) []T {
	var result []T
	for _, part := range parts {
		result = append(result, part...)
	}
	return result
}
func mixedConcatExpected(f collectionFixture, x, y uint64) string {
	a, b := f.values(x)[0], f.values(y)[0]
	middle := []collectionValue{b, a}
	joined := handwrittenMixedConcat([]collectionValue{a, b}, middle, []collectionValue{a})
	left := []collectionValue{b, b}
	changed := handwrittenMixedConcat(joined)
	changed[0] = b
	arrays := [][]collectionValue{joined, handwrittenMixedConcat(middle, left), handwrittenMixedConcat(nil, middle, nil), handwrittenMixedConcat(left, nil, []collectionValue{a}), nil, handwrittenMixedConcat([]collectionValue{b}, middle, []collectionValue{a}), handwrittenMixedConcat(middle, nil, []collectionValue{b}), changed, joined, handwrittenMixedConcat(left, middle, []collectionValue{a}), []collectionValue{a}}
	var out strings.Builder
	for _, values := range arrays {
		writeCollection(&out, values)
	}
	nested := handwrittenMixedConcat([][]collectionValue{middle}, [][]collectionValue{nil, middle}, [][]collectionValue{middle})
	fmt.Fprint(&out, len(nested), " ")
	for _, values := range nested {
		writeCollection(&out, values)
	}
	fmt.Fprint(&out, 3, " ")
	for i := 0; i < 3; i++ {
		writeCollection(&out, middle)
		out.WriteString(a.token)
		out.WriteByte(' ')
	}
	return out.String()
}
