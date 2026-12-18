package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func staticGenericLimitSource(n int) string {
	var source strings.Builder
	source.WriteString("class A{")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&source, "static F%d<T>(v:T):T{return v;}", i)
	}
	source.WriteString("}function result():int64{return A.F0(42);}")
	return source.String()
}

func staticGenericCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`class A{static F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{return A.F(42);}`,
		`class A{static F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{type B=A;B["F"]<uint8>?.(255);return int64(B.F<uint8>(255));}`,
		`class A{static F<T=string>(xs:Array<T>=[]):Array<T>{return xs;}}function result():int64{A.F?.();return len(A.F<int64>());}`,
		`class A{static F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{const f:(v:int64,copy:int64)=>int64=A.F;const g=f;g?.(1);return g(42);}`,
		`class A{static F<Z extends integer,T=int64>(v:T,copy:T=v):T{const width=sizeOf<Z>();return copy;}}function result():int64{const f=A["F"]<uint16>;return f(42);}`,
		`class A{static F<T>(v:T,n:int64=2):T{if(n==0){return v;}return A.F<T>(v,n-1);}}function result():int64{return A.F(42);}`,
		`class A{static F<T extends comparable=int64,U=Array<Array<T>>>(v:U):U{return v;}}function result():int64{const xs:Array<Array<int64>>=[[42]];const ys=A.F<int64>(xs);return arrayRead(arrayRead(ys,0).value,0).value;}`,
		`class A{static F<T=(v:int64)=>int64>(v:T):T{return v;}}function Inc(v:int64):int64{return v+1;}function result():int64{return A.F(Inc)(41);}`,
		`class A{value:int64=1
static F<T>(v:T):T{return v;}}function result():int64{return A.F(42);}`,
		`class A{static F<T extends comparable>(v:T):void{const saved=v;const f=(x:T=saved):void=>{};f?.();}}function result():int64{A.F?.(42);return 0;}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{A.F<int64>?.(42);A["F"]?.(true);return 0;}`,
		staticGenericLimitSource(64),
		`class A{F<T>(v:T):T{return v;}}function result():int64{return new A().F(42);}`,
		classStaticMappedOverloadSource,
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`class A<T>{}function result():int64{return 0;}`,
		`class A{static F<T>(this:A,v:T):T{return v;}}function result():int64{return 0;}`,
		`class A{static F<T>(v:T):int64{return this.n;}}function result():int64{return 0;}`,
		`class A{static F<T>:int64=1;}function result():int64{return 0;}`,
		`class A{static F<T>(v:T):T{return v;}static F(v:int64):int64{return v;}}function result():int64{return 0;}`,
		`class A{static F<T,T>(v:T):T{return v;}}function result():int64{return 0;}`,
		`class A{static F<T=int64,U>(v:T):T{return v;}}function result():int64{return 0;}`,
		`class A{static F<T extends integer=string>(v:T):T{return v;}}function result():int64{return 0;}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{return A.F<uint8>(256);}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{const A=0;return A.F<int64>(42);}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{return new A().F(42);}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{const key="F";return A[key]<int64>(42);}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{const f=A.F<int64>;f<int64>?.(1);return 0;}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{A.F?.();return 0;}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{A.F?.(box(1));return 0;}`,
		`class A{static F<A>(v:A):A{return A.F(v);}}function result():int64{return 0;}`,
		`class A{static F<T={items:Array<int64>]>(v:T):T{return v;}}function result():int64{return 0;}`,
		staticGenericLimitSource(65),
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	for _, source := range classStaticRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	generic := genericOptionalCompilerInputs()
	return append(cases, generic[:len(generic)-len(capturedOptionalCompilerInputs())]...)
}

func testStaticGenericInputs(t *testing.T) {
	for i, c := range staticGenericCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid static generic method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid static generic method rejected", err)
			}
		}) {
			return
		}
	}
}
