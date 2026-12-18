package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func fixedFilterCompilerInputs() []compilerMemoryCase {
	inputs := []compilerMemoryCase{
		{`function result():int64{return len(filter([1,2],(v:int64):boolean=>v>1));}`, false},
		{`function result():int64{const xs:[0]string=[];return len(filter(xs,(v:string):boolean=>true));}`, false},
		{fixedFilterCompositionSource, false},
		{fixedFilterEffectsSource, false},
		{strings.ReplaceAll(fixedFilterHelpers, "export ", "") + `function result():int64{return len(All(["a","b","b","a"]));}`, false},
	}
	for _, body := range []string{
		`return filter([1,2],(v:int64):boolean=>true);`,
		`return len(filter([1,2],(v:int64):int64=>v));`,
		`return len(filter([1,2],(v:uint8):boolean=>true));`,
		`return len(filter([1,2],(v:int64,i:uint32):boolean=>true));`,
		`return len(filter([1,2]));`,
		`return len(filter([1,2],(v:int64):boolean=>true,1));`,
		`return len(filter<int64>([1,2],(v:int64):boolean=>true));`,
		`const cb:(v:int64)=>boolean=null;return len(filter([1,2],cb));`,
		`const xs:[0]int64=[];const cb:(v:int64)=>boolean=null;return len(filter(xs,cb));`,
		`const cb:(v:int64)=>boolean=null;return len(filter([1,2],cb??null));`,
		`let limit=1;return len(filter([1,2],(v:int64):boolean=>v==limit));`,
		`const owner=box(1);return len(filter([1,2],(v:int64):boolean=>v==boxRead(owner)));`,
	} {
		inputs = append(inputs, compilerMemoryCase{`function result():int64{` + body + `}`, true})
	}
	for _, source := range []string{
		`function F<T>(xs:[0]T):Array<T>{return filter(xs,(v:T):boolean=>true);}`,
		`function F<T>(xs:[0]{v:T}):Array<{v:T}>{return filter(xs,(v:{v:T}):boolean=>true);}`,
		`function F(xs:[0]Box<int64>):int64{return len(filter(xs,(v:Box<int64>):boolean=>true));}`,
		`function F(xs:[1]int64):[1]int64{return filter(xs,(v:int64):boolean=>true);}`,
	} {
		inputs = append(inputs, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return inputs
}

func testFixedFilterRejections(t *testing.T) {
	for i, test := range fixedFilterCompilerInputs() {
		if !test.reject {
			continue
		}
		out, err := generateCPPImport(t, test.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("invalid fixed filter case %d emitted: %v", i, err)
		}
	}
	for _, source := range []string{
		`function result():int64{return len(filter([1,2],(v:int64):boolean=>true));}`,
		`function result():int64{const xs:[0]int64=[];return len(filter(xs,(v:int64):boolean=>true));}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8})
		if err == nil || len(out) != 0 {
			t.Fatal("owning filter escaped freestanding profile", err)
		}
	}
}

func testFixedFilterCompilerMemory(t *testing.T) {
	inputs := fixedFilterCompilerInputs()
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d compiler inputs: five accepted and sixteen normally rejected fixed-filter cases", len(inputs))
}
