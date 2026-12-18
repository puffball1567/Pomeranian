package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"testing"
)

func capturedOptionalCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function result():int64{const base=10;const f=(v:int64=base):int64=>v+base;f?.();f?.(7);return 0;}`,
		`function result():int64{const base=10;const f=(v:int64=base):void=>{};const alias=f;const again=alias;again?.();return 0;}`,
		`function result():int64{const base=10;((v:int64=base):int64=>v+base)?.();return 0;}`,
		`function result():int64{((v:int64=42):int64=>v)?.();return 0;}`,
		`class A{value:int64;read(v:int64=this.value):int64{return this.value+v;}}function result():int64{let a=new A(10);const f=a.read;a.value=20;f?.();const g=f;g?.();return 0;}`,
		`class A{value:int64;read(v:int64,other:int64=v+this.value):void{}}function result():int64{const a=new A(10);const f=a.read;f?.(7);return 0;}`,
		`function result():int64{const prefix="long-owning-string-0123456789";const f=(v:string=prefix,copy:string=v):Array<string>=>[prefix,v,copy];f?.();return 0;}`,
		`function result():int64{const xs:Array<string>=["a","b"];const f=(v:Array<string>=xs):Array<string>=>v;f?.();return 0;}`,
		`function result():int64{const base=10;const f=(v:int64=base):int64=>v;const alias=f;const relay=(v:int64=alias()):void=>{alias?.(v);};relay?.();return 0;}`,
		`function result():int64{const base=10;const f=(v:int64=base):void=>{};{const base=20;f?.();}return 0;}`,
		`function F<T extends comparable>(v:T):void{const saved=v;const f=(x:T=saved):void=>{};f?.(v);}function result():int64{F(42);return 0;}`,
		`function F<T extends comparable>(v:T):void{const saved=v;const f=(x:T=saved):void=>{};f?.();}function result():int64{F(42);return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`function result():int64{const base=1;const f=(v:int64,other:int64=base):void=>{};f?.();return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};f?.(true);return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};f?.(1,2);return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};f<int64>?.();return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};f<int64>?.(1);return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};(f<int64>)?.(1);return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):int64=>v;return f?.();}`,
		`function result():int64{let base=1;const f=(v:int64=base):void=>{};f?.();return 0;}`,
		`function result():int64{const f=(v:int64=base):void=>{};const base=1;f?.();return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};let g=f;g?.();return 0;}`,
		`function result():int64{const base=1;const f=(v:int64=base):void=>{};const xs=[f];return 0;}`,
		`function F():(v:int64)=>int64{const base=1;const f=(v:int64=base):int64=>v;return f;}function result():int64{return 0;}`,
		`function result():int64{const p=box(1);const f=(v:int64=boxRead(p)):void=>{};f?.();return 0;}`,
		`class A{value:int64;read(v:int64=this.value):void{}}function result():int64{const a=new A(1);const f=a.read;f<int64>?.(1);return 0;}`,
		`class A{value:int64;read(v:int64,other:int64=this.value):void{}}function result():int64{const a=new A(1);const f=a.read;f?.();return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return append(cases, optionalKnownCompilerInputs()...)
}

func testCapturedOptionalInputs(t *testing.T) {
	for i, c := range capturedOptionalCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid captured optional call accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid captured optional call rejected", err)
			}
		}) {
			return
		}
	}
}
