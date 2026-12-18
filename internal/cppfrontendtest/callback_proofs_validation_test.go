package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func callbackProofCompilerInputs() []compilerMemoryCase {
	inputs := []compilerMemoryCase{
		{strings.ReplaceAll(callbackProofHelpers, "export ", "") + `function result():int64{return len(ObserveProofs("a","b",true).arrays[0]);}`, false},
		{callbackProofEffectsSource, false},
		{`function result():int64{const xs:Array<int64>=[1];const cb=(v:int64):int64=>v;const alias=cb;return arrayRead(map(xs,alias),0).value;}`, false},
		{`function A(v:int64):int64{return v;}function B(v:int64):int64{return v+1;}function F(flag:boolean):int64{const xs:Array<int64>=[1];const cb=flag?A:B;return arrayRead(map(xs,cb),0).value;}function result():int64{return F(true);}`, false},
		{`function F<T extends comparable>(a:T):Array<T>{const xs:Array<T>=[a];const cb=(v:T):T=>v;const forward=():Array<T>=>map(xs,cb);const wrap=():Array<T>=>{const inner=():Array<T>=>forward();return inner();};return wrap();}function result():int64{return len(F("owned"));}`, false},
		{`function F<T extends comparable>(a:T):Array<{items:Array<T>}>{const xs:Array<T>=[a];const cb=(v:T):{items:Array<T>}=>{return {items:[v]};};const alias=cb;return map(xs,alias);}function result():int64{return len(F("owned"));}`, false},
	}
	for _, body := range []string{
		`const xs:Array<int64>=[];const cb:(v:int64)=>int64=null;return len(map(xs,cb));`,
		`const xs:Array<int64>=[];let cb=(v:int64):int64=>v;return len(map(xs,cb));`,
		`const xs:Array<int64>=[];let cb=(v:int64):int64=>v;const alias=cb;return len(map(xs,alias));`,
		`const xs:Array<int64>=[];const cb:(v:int64)=>int64=null;const alias=cb;return len(map(xs,alias));`,
		`const xs:Array<int64>=[];const cb:(v:int64)=>int64=null;return len(map(xs,cb??null));`,
		`const xs:Array<int64>=[];const cb=(v:int64):void=>{};return len(map(xs,cb));`,
		`const xs:Array<int64>=[];const cb=(v:int64):int64=>v;return len(filter(xs,cb));`,
		`const xs:Array<int64>=[];const cb=(v:uint8):int64=>0;return len(map(xs,cb));`,
		`const xs:Array<int64>=[];const cb=(v:int64,i:uint32):int64=>v;return len(map(xs,cb));`,
		`const xs:Array<int64>=[];let cb:(v:int64)=>int64=null;const relay=():Array<int64>=>map(xs,cb);return len(relay());`,
		`const xs:Array<int64>=[];const alias=cb;const cb=(v:int64):int64=>v;return len(map(xs,alias));`,
		`const xs:Array<int64>=[];const cb=(v:int64):int64=>v;const alias:(v:string)=>string=cb;return len(map(xs,alias));`,
	} {
		inputs = append(inputs, compilerMemoryCase{`function result():int64{` + body + `}`, true})
	}
	for _, source := range []string{
		`function F(cb:(v:int64)=>int64):int64{const xs:Array<int64>=[];const alias=cb;return len(map(xs,alias));}`,
		`function F(flag:boolean):int64{const xs:Array<int64>=[];const cb:(v:int64)=>int64=flag?((v:int64):int64=>v):null;return len(map(xs,cb));}`,
		`function F<T>(a:T):Array<T>{const cb=(v:T):T=>v;const xs:Array<T>=[a];return map(xs,cb);}`,
		`function F():int64{const xs:Array<int64>=[];const owner=box(1);const cb=(v:int64):int64=>boxRead(owner);return len(map(xs,cb));}`,
	} {
		inputs = append(inputs, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return inputs
}

func testCallbackProofRejections(t *testing.T) {
	for i, test := range callbackProofCompilerInputs() {
		if !test.reject {
			continue
		}
		out, err := generateCPPImport(t, test.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("invalid callback proof case %d emitted: %v", i, err)
		}
	}
}

func testCallbackProofCompilerMemory(t *testing.T) {
	inputs := callbackProofCompilerInputs()
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d compiler inputs: six accepted and sixteen normally rejected immutable-callback cases", len(inputs))
}
