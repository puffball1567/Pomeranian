package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"testing"
)

func optionalKnownCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function F(v:int64=42):int64{return v;}function result():int64{F?.();F?.(7);return 0;}`,
		`function F(v:int64):void{}function F(v:boolean):void{}function result():int64{F?.(int64(1));F?.(true);return 0;}`,
		`function F(v:uint8,b:uint8=v+1):void{}function F(v:boolean):void{}function result():int64{F?.(uint8(255));return 0;}`,
		`class A{static F(v:int64=42):void{}static F(v:boolean):void{}}function result():int64{type Local=A;Local.F?.();Local["F"]?.(true);return 0;}`,
		`function F(v:int64=42):void{}function result():int64{const f=F;const alias=f;alias?.();const a=(v:int64=42):void=>{};a?.();return 0;}`,
		`function F(v:int64=42):void{}function result():int64{let f:(v:int64)=>void=F;f?.(7);return 0;}`,
		`function F(v:int64=42):void{}function result():int64{const F:(v:int64)=>void=null;F?.(7);return 0;}`,
		`class A{static Take(p:Box<int64>=box(42)):void{boxRead(p);}}function result():int64{A.Take?.();return 0;}`,
		`class A{static Make():Array<string>{return ["owned"];}}function result():int64{A.Make?.();return 0;}`,
		`function F<T=int64>(v:T):T{return v;}function result():int64{F?.(7);return 0;}`,
		`function F(v:int64=1):void{}function F(v:boolean):void{}function result():int64{const a:int64=7;const f=():void=>F?.(a);f();return 0;}`,
		`class A{static F(v:int64=1):void{}static F(v:boolean):void{}}function result():int64{type Local=A;const a:int64=7;const f=():void=>Local.F?.(a);f();return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`function F(v:int64=1):void{}function F(v:boolean=true):void{}function result():int64{F?.();return 0;}`,
		`function F(v:uint8):void{}function F(v:boolean):void{}function result():int64{F?.(1);return 0;}`,
		`function F(v:int64):void{}function F(v:boolean):void{}function result():int64{F?.("wrong");return 0;}`,
		`function F(v:int64):void{}function result():int64{F?.();return 0;}`,
		`function F(v:int64=1):void{}function result():int64{F?.(1,2);return 0;}`,
		`function F(v:int64=1):void{}function result():int64{F<int64>?.();return 0;}`,
		`function F(v:int64=1):void{}function result():int64{const f=F;f<int64>?.();return 0;}`,
		`function F(v:int64=1):void{}function result():int64{let f:(v:int64)=>void=F;f?.();return 0;}`,
		`function F(v:int64=1):void{}function result():int64{const f:(v:int64)=>void=null;f?.();return 0;}`,
		`function F(v:int64=1):void{}function result():int64{const F:(v:int64)=>void=null;F?.();return 0;}`,
		`function F(v:int64=1):int64{return v;}function result():int64{return F?.();}`,
		`class A{static F(v:int64=1):void{}static F(v:boolean=true):void{}}function result():int64{A.F?.();return 0;}`,
		`class A{static F(v:int64):void{}}function result():int64{type Local=A;const Local=7;Local.F?.(1);return 0;}`,
		`class A{static F(v:int64):void{}}function result():int64{type Local=A;const f=():void=>{const Local=7;Local.F?.(1);};f();return 0;}`,
		`class A{static F(v:int64):void{}}function result():int64{const key="F";A[key]?.(1);return 0;}`,
		`class A{F(v:int64):void{}}function result():int64{A.F?.(1);return 0;}`,
		`class A{}function result():int64{A.Missing?.();return 0;}`,
		`class A{static F(v:int64=1):void{}static get action():(v:int64)=>void{return A.F;}}function result():int64{A.action?.();return 0;}`,
		`class A{static Take(p:Box<int64>):void{boxRead(p);}}function result():int64{A.Take?.(box(42));return 0;}`,
		`class A{static Take():Box<int64>{return box(42);}}function result():int64{A.Take?.();return 0;}`,
		`class A{static F(...v:Array<int64>):void{}}function result():int64{A.F?.([1]);return 0;}`,
		`function F(v:int64=1):void{}function F(...v:Array<boolean>):void{}function result():int64{F?.();return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return cases
}

func testOptionalKnownInputs(t *testing.T) {
	for i, c := range optionalKnownCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid optional known call accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid optional known call rejected", err)
			}
		}) {
			return
		}
	}
}
