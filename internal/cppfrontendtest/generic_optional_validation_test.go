package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"testing"
)

func genericOptionalCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F?.(42);F?.(true,false);return 0;}`,
		`function F<T>(v:T,copy:T=v):T{return copy;}function result():int64{F<uint8>?.(255);return 0;}`,
		`function F<T=string>(xs:Array<T>=[]):void{}function result():int64{F?.();return 0;}`,
		`function F<T=int64,U=T>(a:T,b:U,copy:U=b):void{}function result():int64{F<int16>?.(int16(1),int16(2));return 0;}`,
		`function F<T extends comparable>(emit:(v:T)=>void,v:T,copy:T=v):void{emit(copy);}function Trace(v:int64):void{}function result():int64{F?.(Trace,42);return 0;}`,
		`function F<T>(v:T,copy:T=v):T{return copy;}function result():int64{const f:(v:int64,copy:int64)=>int64=F;const alias=f;alias?.(7);return 0;}`,
		`function F<Z extends integer,T=int64>(v:T,copy:T=v):T{const width=sizeOf<Z>();return copy;}function result():int64{const f=F<uint16>;{const F=0;f?.(1,2);}return 0;}`,
		`function F<T extends comparable>(v:T):void{const saved=v;const f=(x:T=saved):void=>{};const g=f;const relay=(x:T=saved):void=>{g?.(x);};relay?.();}function result():int64{F(42);return 0;}`,
		`function F<Z extends integer,T extends comparable>(v:T):void{const saved=v;((x:T=saved):void=>{const width=sizeOf<Z>();})?.();}function result():int64{F<uint16,string>("owned");return 0;}`,
		`function F<T extends integer>():void{const f=(n:int64=0):void=>{const width=sizeOf<T>();};f?.();}function result():int64{F<int16>();return 0;}`,
		`function F<T extends integer>(v:T,copy:T=v):void{}function result():int64{F?.(uint8(255));return 0;}`,
		`function F<T=string>(xs:Array<T>=[]):Array<T>{return xs;}function result():int64{F?.();F<int64>?.();return 0;}`,
		`function F<T>(v:T):Array<T>{return [v];}function result():int64{F?.("long-owning-string-0123456789");return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function G<T extends comparable>(v:T):void{const saved=v;const f=():void=>{F?.(saved);};f?.();}function result():int64{G(1);G(true);return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F?.();return 0;}`,
		`function F<T>(xs:Array<T>=[]):void{}function result():int64{F?.();return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F?.(1,true);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F?.(1,2,3);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F<uint8>?.(256);return 0;}`,
		`function F<T extends integer>(v:T,copy:T=v):void{}function result():int64{F?.(true);return 0;}`,
		`function F<T extends signedInteger>(v:T,copy:T=v):void{}function result():int64{F<uint8>?.(1);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F<int64,boolean>?.(1);return 0;}`,
		`function F<T,U>(v:T,copy:T=v):void{}function result():int64{F?.(1);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{const f=F<int64>;f<int64>?.(1);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{let f=F<int64>;f?.(1);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{const f:(a:int64,b:int64)=>void=null;f?.(1);return 0;}`,
		`function F<T>(v:T,copy:T=v):T{return copy;}function result():int64{return F?.(1);}`,
		`function F<T>(...v:Array<T>):void{}function result():int64{F?.(1,true);return 0;}`,
		`function F<T>(v:T,copy:T=v):void{}function result():int64{F?.(box(1));return 0;}`,
		`function F<T>(v:T):Box<int64>{return box(1);}function result():int64{F?.(1);return 0;}`,
		`function F<T extends comparable>(v:T):void{const saved=v;const f=(x:T=saved):void=>{};f<int64>?.();}function result():int64{F(1);return 0;}`,
		`function F<T extends comparable>(v:T):void{const f=(x:T=v):void=>{};f?.();}function result():int64{F(1);return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return append(cases, capturedOptionalCompilerInputs()...)
}

func testGenericOptionalInputs(t *testing.T) {
	for i, c := range genericOptionalCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid generic optional call accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid generic optional call rejected", err)
			}
		}) {
			return
		}
	}
}
