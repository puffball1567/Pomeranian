package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func aggregateGenericCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{aggregateGenericFiles()}
	for _, source := range []string{
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T extends comparable>(a:T):boolean{return Same({value:a},{value:a});}function result():int64{return F(42)?42:0;}`,
		`function Empty<T extends comparable,U extends comparable={value:T}>(a:T):Array<U>{return [];}function result():int64{return len(Empty(42));}`,
		`function Empty<T extends comparable,U extends comparable={value:T},V extends comparable={rows:[2]U}>(a:T):Array<V>{return [];}function result():int64{return len(Empty(42));}`,
		`function Empty<T extends comparable,U extends comparable={value:[2]T}>(a:T):Array<U>{return [];}function result():int64{const callback=Empty<int64>;const xs=append(callback(1),{value:[20,22]});return arrayRead(xs,0).value.value[1]+20;}`,
		`function Echo<U={run:(n:int64)=>int64}>(value:U):U{return value;}function Identity(n:int64):int64{return n;}function result():int64{const callback=Echo;return callback({run:Identity}).run(42);}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T>(a:T):boolean{return Same({value:a},{value:a});}`,
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T>(a:T):boolean{return Same([a],[a]);}`,
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T>(a:T):boolean{const empty:[0]T=[];return Same(empty,empty);}`,
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T extends comparable>(a:Array<T>):boolean{return Same(a,a);}`,
		`function Same<V extends comparable>(a:V,b:V):boolean{return a==b;}function F<T extends comparable>(a:T):boolean{const items:Array<int64>=[1];const p={value:a,items:items};return Same(p,p);}`,
		`function Empty<T,U={value:T}>(a:T):Array<U>{return [];}`,
		`function Empty<T,U={value:[2]T}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U={value:V},V=int64>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U={value:U}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U extends number={value:T}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U={value:T,owner:Box<int64>}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U extends comparable={value:T,items:Array<int64>}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U extends comparable={value:T,run:()=>int64}>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U={value:T},V>(a:T):Array<U>{return [];}`,
		`function Empty<T extends comparable,U={value:T}>(a:T):Array<U>{return [];}function Run():int64{const xs=Empty<int64,boolean>(1);return len(append(xs,{value:2}));}`,
		`function Empty<T extends comparable,U={value:T}>(a:T):Array<U>{return [];}function Run():int64{const xs=Empty(1);return len(append(xs,{other:2}));}`,
		`function Empty<T extends comparable,U={value:T}>(a:T):Array<U>{return [];}function Run():int64{const xs=Empty(1);return len(append(xs,{value:"wrong"}));}`,
		`function Empty<T extends comparable,U={value:T}>(a:T):Array<U>{return [];}function Run():int64{const callback:()=>Array<{value:int64}>=Empty<int64>;return len(callback());}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testAggregateGenericMemory(t *testing.T) {
	cases := aggregateGenericCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: six accepted and %d normally rejected", len(cases), len(cases)-6)
}
