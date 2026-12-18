package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func genericArrowsCompilerInputs() []compilerMemoryCase {
	inputs := []compilerMemoryCase{
		{strings.ReplaceAll(genericArrowsHelpers, "export ", "") + `function result():int64{return len(ObserveArrows("a","b",uint64(5),true).arrays[0]);}`, false},
		{genericArrowsEffectsSource, false},
		{`function F<Z extends integer,A extends comparable=string>(a:A):A{const saved=a;return ((v:A=saved):A=>{const width=sizeOf<Z>();return v;})();}function result():int64{return F<int8>("yes")=="yes"?42:0;}`, false},
		{`function F<T extends comparable>(a:T):Array<{items:Array<T>}>{const saved=a;const xs:Array<T>=[a];return map(xs,(v:T):{items:Array<T>}=>{const copy:{items:Array<T>}={items:[v,saved]};return ((r:{items:Array<T>}):{items:Array<T>}=>r)(copy);});}function result():int64{return len(F("owned"));}`, false},
		{`function F<T extends integer>(a:T,b:T):T{const copy=a;const f=(v:T):T=>v+copy;const alias=f;return alias(b);}function result():int64{return int64(F(int8(40),int8(2)));}`, false},
		{`function F<T extends number>(a:T):[1]T{return map([a],(v:T):T=>v+v);}function result():int64{return F(float32(21.0))[0]==float32(42.0)?42:0;}`, false},
	}
	for _, source := range []string{
		`function F<T>(a:T):[1]T{return map([a],(v:T):T=>v);}`,
		`function F<T>(a:T):int64{return ((v:int64):int64=>v)(42);}`,
		`function F<T extends comparable>(a:T):T{let saved=a;return ((v:T):T=>saved)(a);}`,
		`function F<T extends comparable>(a:T):(v:T)=>T{const saved=a;return (v:T):T=>saved;}`,
		`function F<T extends comparable>(a:T):T{const saved=a;return ((v:T):T=>{saved=v;return saved;})(a);}`,
		`function F<T extends comparable>(a:T):Array<T>{const cb:(v:T)=>boolean=null;return filter([a],cb);}`,
		`function F<T extends comparable>(a:T):[1]T{return map([a],(v:int64):int64=>v);}`,
		`function F<T extends comparable>(a:T):T{const owner=box(1);return ((v:T):T=>boxRead(owner)==1?v:a)(a);}`,
		`function F<T extends comparable>(a:T):T{const saved=a;const f=(v:T):T=>saved;let alias=f;return alias(a);}`,
		`function F<T extends comparable>(a:T):T{const f=(v:T):T=>saved;const saved=a;return f(a);}`,
		`function F<T extends comparable>(a:T):Array<T>{return filter([a],(v:T):int64=>1);}`,
		`function F<T extends comparable>(a:T):T{return ((v:T):T=>v+v)(a);}`,
		`function F<T extends number>(a:T):int64{return ((v:T):int64=>int64(v)<<v)(a);}`,
		`function F<T extends comparable>(a:T):T{return ((v:T):T=>v)<T>(a);}`,
	} {
		inputs = append(inputs, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return inputs
}

func testGenericArrowsRejections(t *testing.T) {
	for i, test := range genericArrowsCompilerInputs() {
		if !test.reject {
			continue
		}
		out, err := generateCPPImport(t, test.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("invalid generic arrow %d emitted: %v", i, err)
		}
	}
}

func testGenericArrowsCompilerMemory(t *testing.T) {
	inputs := genericArrowsCompilerInputs()
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d compiler inputs: six accepted and fourteen normally rejected generic-arrow cases", len(inputs))
}
