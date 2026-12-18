package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func automaticValueFlowCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function result():int64{const m=true?mapSet(new Map<string,int64>(),"x",42):new Map<string,int64>();return mapGet(m,"x").value;}`,
		`function F(flag:boolean,a:Map<string,Map<boolean,int64>>,b:Map<string,Map<boolean,int64>>):Map<string,Map<boolean,int64>>{return flag?a:b;}function result():int64{return 0;}`,
		`function F(v:{rows:Array<Map<string,Array<string>>>}):void{}function result():int64{defer F({rows:[new Map<string,Array<string>>() ]});return 0;}`,
		`function F(v:()=>Map<string,int64>):void{}function G():Map<string,int64>{return new Map<string,int64>();}function result():int64{defer F(G);return 0;}`,
		`function F(v:()=>int64):void{}function result():int64{const fn:()=>int64=null;defer F(fn);return 0;}`,
		`function F<T extends comparable>(v:{row:Map<string,T>}):void{}function G<T extends comparable>(v:{row:Map<string,T>}):void{defer F<T>(v);}function result():int64{G({row:new Map<string,int64>()});return 0;}`,
		`function F<T>(v:T):void{}function G<U extends comparable>(v:U):void{defer F(v);}function result():int64{G(1);return 0;}`,
		`function F<T>(v:T):void{}function G():void{}function result():int64{defer F(G);defer F(new Map<boolean,Array<string>>());return 0;}`,
		`class Stamp{value:complex128;pair:[2]complex64;}function F(v:Stamp):void{}function result():int64{defer F(new Stamp(complex128(1.0,2.0),[complex64(0.0,1.0),complex64(1.0,0.0)]));return 0;}`,
		`function F<T>(v:T):void{}function G<U extends comparable>(v:U):void{defer F(v);}function result():int64{G(complex128(1.0,2.0));return 0;}`,
		strings.Replace(valueFlowEffects, `import cpp {Record,Next} from "output";`, `function Record(n:int64):void{}function Next(n:int64):int64{return n;}`, 1),
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function result():int64{const m=1?new Map<string,int64>():new Map<string,int64>();return len(m);}`,
		`function result():int64{const m=true?new Map<string,int64>():new Map<boolean,int64>();return len(m);}`,
		`function F(v:Map<string,Box<int64>>):void{}function result():int64{defer F(new Map<string,Box<int64>>());return 0;}`,
		`function F(v:()=>Box<int64>):void{}function G():Box<int64>{return box(1);}function result():int64{defer F(G);return 0;}`,
		`function F(v:(r:Ref<int64>)=>void):void{}function G(r:Ref<int64>):void{}function result():int64{defer F(G);return 0;}`,
		`function F<T>(v:T):void{}function G<U>(v:U):void{defer F(v);}function result():int64{G(1);return 0;}`,
		`function F<T>(v:Map<string,T>):void{defer G(v);}function G<T>(v:T):void{}function result():int64{return 0;}`,
		`function F():void{}function G(fn:()=>void):void{defer fn();}function result():int64{G(F);return 0;}`,
		`function F(v:Map<string,int64>):void{throw 1;}function result():int64{try{defer F(new Map<string,int64>());}catch(e){}return 0;}`,
		`function F(v:()=>int64):void{}function result():int64{const n=42;const fn=():int64=>n;defer F(fn);return 0;}`,
		`function F<T extends comparable>(v:T):void{}function result():int64{defer F(new Map<string,int64>());return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	deep := strings.Repeat("Map<boolean,", 36) + "int64" + strings.Repeat(">", 36)
	cases = append(cases, compilerMemoryCase{`function F(v:` + deep + `):void{}function result():int64{return 0;}`, true})
	return cases
}

func testAutomaticValueFlowRejections(t *testing.T) {
	for i, c := range automaticValueFlowCompilerInputs() {
		options := sourcecompiler.Options{Emit: "cpp", CPPBindings: deferredCatalog(t)}
		out, err := generateCPPImport(t, c.source, options)
		if c.reject {
			if err == nil || len(out) != 0 {
				t.Fatal("invalid retained/selected value emitted", i, err)
			}
		} else if err != nil || len(out) == 0 {
			t.Fatal("valid retained/selected value rejected", i, err)
		}
	}
	const hosted = `function F(v:Map<string,int64>):void{}function result():int64{defer F(true?new Map<string,int64>():new Map<string,int64>());return 0;}`
	if out, err := generateCPPImport(t, hosted, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("automatic value joins bypassed freestanding profile")
	}
}
