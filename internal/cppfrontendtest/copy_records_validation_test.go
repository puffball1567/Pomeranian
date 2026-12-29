package cppfrontendtest

import (
	"strings"
	"testing"
)

func copyRecordCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{strings.ReplaceAll(copyRecordHelpers(), "export ", "") + `function result():int64{return Project(Make<int64>(42,[],Identity));}`, false}}
	for _, source := range []string{
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):{items:Array<T>,value:T}{return p;}function result():int64{return F<int64>({items:[42],value:42}).value;}`,
		`function F<T extends comparable>(p:{run:(v:T)=>T,value:T}):{run:(v:T)=>T,value:T}{return p;}function Id(v:int64):int64{return v;}function result():int64{const p=F({run:Id,value:int64(42)});return p.run(p.value);}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):[2]{items:Array<T>,value:T}{return [p,p];}function result():int64{return F<int64>({items:[],value:42})[1].value;}`,
		`function F<T extends comparable,R={items:Array<T>,value:T}>(v:T,p:R):R{return p;}function result():int64{const p:{items:Array<int64>,value:int64}={items:[],value:42};return F<int64>(42,p).value;}`,
		`function F<T extends comparable>(v:T):{items:Array<T>,run:(v:T)=>T,value:T}{return {items:[],run:null,value:v};}function result():int64{return F(42).value;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(p:{items:Array<T>,value:T}):T{return p.value;}`,
		`function F<T>(p:{run:(v:T)=>T,value:T}):T{return p.value;}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):boolean{return p==p;}`,
		`function F<T extends comparable>(p:{run:(v:T)=>T,value:T}):boolean{return p==p;}`,
		`function F<T extends comparable,R extends comparable={items:Array<T>,value:T}>(v:T):T{return v;}`,
		`function F<T extends comparable,R extends comparable={run:(v:T)=>T,value:T}>(v:T):T{return v;}`,
		`function F<T>(p:Array<{items:Array<T>,value:T}>):int64{return len(p);}`,
		`function F<T>(p:Array<{run:(v:T)=>T,value:T}>):int64{return len(p);}`,
		`function F<T extends comparable>(p:{owner:Box<int64>,value:T}):T{return p.value;}`,
		`function F<T extends comparable>(p:{lookup:Map<string,Box<int64>>,value:T}):T{return p.value;}`,
		`function F<T extends comparable>(p:{run:(v:Channel<int64>)=>T,value:T}):T{return p.value;}`,
		`function F<T extends comparable>(p:{run:(v:T)=>Task<int64>,value:T}):T{return p.value;}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):T{return p.value;}function Bad():int64{return F({items:[true],value:42});}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):T{return p.value;}function Bad():int64{return F({items:[42]});}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):T{p.items=[true];return p.value;}`,
		`function F<T extends comparable>(p:{run:(v:T)=>T,value:T}):T{return p.run(true);}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):T{return p.missing;}`,
		`function F<T extends comparable>(p:{items:Array<T>,value:T}):T{const q=p;q.value=p.value;return q.value;}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}
func testCopyRecordMemory(t *testing.T) {
	cases := copyRecordCompilerInputs()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compiler inputs: six accepted and eighteen rejected normally", len(cases))
}
