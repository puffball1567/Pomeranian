package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func defaultAliasCompilerInputs() []compilerMemoryCase {
	inputs := []compilerMemoryCase{
		{strings.ReplaceAll(defaultAliasHelpers, "export ", "") + `function result():int64{return len(ObserveDefaults("a","b").arrays[0]);}`, false},
		{defaultAliasEffectsSource, false},
		{`function F(F:int64=7):int64{return F;}function result():int64{const f=F;const g=f;{const F=0;return (g)();}}`, false},
		{`function result():int64{const f=(v:int64=42):int64=>v;const g=f;const h=g;return (h)();}`, false},
		{`function F(a:int64,b:int64=2):int64{return a+b;}function F(a:string,b:string="!"):string{return a+b;}function result():int64{const f:(a:int64,b:int64)=>int64=F;const g=f;return g(40);}`, false},
		{`function F<Z extends integer,A extends comparable=string>(v:A,w:A=v):A{return w;}function result():int64{const f=F<int8>;const g=f;return g("yes")=="yes"?42:0;}`, false},
	}
	for _, body := range []string{
		`const f=(v:int64=1):int64=>v;let g=f;return g();`,
		`let f=(v:int64=1):int64=>v;const g=f;return g();`,
		`const f=(v:int64=1):int64=>v;const h=(v:int64=2):int64=>v;const g=true?f:h;return g();`,
		`const f=(v:int64=1):int64=>v;const absent:(v:int64)=>int64=null;const g=absent??f;return g();`,
		`const f=(v:int64=1):int64=>v;let g=f;g?.();return 0;`,
		`const f=(v:int64=1):int64=>v;const g=f;return g(1,2);`,
		`const f=(v:int64=1):int64=>v;const g=f;return g<int64>();`,
		`const f=(v:int64=1):int64=>v;const g=f;return (g<int64>)();`,
		`const f=(v:int64=1):int64=>v;const g:(v:string)=>string=f;return 0;`,
		`const f=(v:int64=1):int64=>v;{const g=f;const f=(v:int64=2):int64=>v;return g();}`,
		`const f=(v:int64=1):int64=>v;const xs=[f];return xs[0]();`,
		`const f=(v:int64=1):int64=>v;const g=f;const relay=():int64=>g();return relay;`,
	} {
		inputs = append(inputs, compilerMemoryCase{`function result():int64{` + body + `}`, true})
	}
	for _, source := range []string{
		`function Call(cb:(v:int64)=>int64):int64{return cb();}`,
		`function F<T>(v:T,w:T=v):T{return w;}function G<T>(a:T):T{const f=F<T>;const g=f;return g(a);}`,
		`function F(v:int64=1):int64{return v;}function Make():(v:int64)=>int64{return F;}function Call():int64{return Make()();}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function Call():int64{const f=F;const g=f;const escape=[g];return g();}`,
	} {
		inputs = append(inputs, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return inputs
}

func testDefaultAliasRejections(t *testing.T) {
	for i, test := range defaultAliasCompilerInputs() {
		if !test.reject {
			continue
		}
		out, err := generateCPPImport(t, test.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("invalid default-alias case %d emitted: %v", i, err)
		}
	}
}

func testDefaultAliasCompilerMemory(t *testing.T) {
	inputs := defaultAliasCompilerInputs()
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d compiler inputs: six accepted and sixteen normally rejected default-alias cases", len(inputs))
}
