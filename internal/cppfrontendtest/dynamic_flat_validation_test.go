package cppfrontendtest

import (
	"strings"
	"testing"
)

func dynamicFlatCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{strings.ReplaceAll(dynamicFlatHelpers(), "export ", "") + `function result():int64{const rows:Array<Array<int64>>=[[42]];return arrayRead(FlatDD(rows),0).value;}`, false}}
	for _, source := range []string{
		`function result():int64{const xs:Array<Array<string>>=[[],["owned\0🐱"]];return len(arrayRead(flat(xs),0).value);}`,
		`function result():int64{const xs:[2]Array<int64>=[[20],[]];return len(flat(xs));}`,
		`const D:uint16=2;function result():int64{const xs:[2][1]Array<int64>=[[[20]],[[22]]];return len(flat(xs,D));}`,
		`function result():int64{const bias=1;const inputs:int64[2]=[20,21];const xs=flatMap(inputs,(v:int64):Array<int64>=>[v+bias]);return len(xs);}`,
		`function result():int64{const xs:Array<[0]int64>=[[],[]];const empty:[0]Array<int64>=[];return len(flat(xs))+len(flat(empty));}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(xs:Array<Array<T>>):Array<T>{return flat(xs);}`,
		`function F<T>(xs:[0]Array<T>):Array<T>{return flat(xs);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,0);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,8);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,-1);}`,
		`function F(xs:Array<Array<int64>>,depth:int64):Array<int64>{return flat(xs,depth);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,1.0);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,true);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,2);}`,
		`function F(xs:Array<int64>):Array<int64>{return flat(xs);}`,
		`function F(xs:Array<Array<int64>>):[1]int64{return flat(xs);}`,
		`function F(xs:Array<Array<int64>>):Array<boolean>{return flat(xs);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat<int64>(xs);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,1,1);}`,
		`function F(xs:Array<Array<Box<int64>>>):int64{return len(flat(xs));}`,
		`function F(xs:Array<Array<(c:Channel<int64>)=>int64>>):int64{return len(flat(xs));}`,
		`const DEPTH:int64=0;function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,DEPTH);}`,
		`function F(xs:Array<Array<int64>>):Array<int64>{return flat(xs,len(xs));}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}
func testDynamicFlatMemory(t *testing.T) {
	cases := dynamicFlatCompilerInputs()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compiler inputs: six accepted and eighteen normally rejected", len(cases))
}
