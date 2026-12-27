package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func genericExtensionSegmentSource(n int) string {
	return `function F<T>(this:T,...xs:Array<T>):int64{return len(xs);}function result():int64{const n:int64=1;return n.F(` + strings.TrimSuffix(strings.Repeat("1,", n), ",") + `);}`
}

func genericExtensionCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=42;return n.F();}`,
		`function F<T>(this:int64,v:T):T{return v;}function result():int64{const n:int64=1;return n.F(42);}`,
		`function F<T>(this:T,v:T=this):T{return v;}function result():int64{const n:int64=42;return n.F();}`,
		`function F<T>(this:T,...xs:Array<T>):Array<T>{return [this,...xs];}function result():int64{const n:int64=1;return len(n.F(2,...[3]));}`,
		`function F<T extends comparable>(this:Array<T>):T{return arrayRead(this,0).value;}function result():int64{const xs:Array<int64>=[42];return xs.F();}`,
		`function F<T extends comparable>(this:{a:T,b:T}):T{return this.a;}function result():int64{const r:{a:int64,b:int64}={a:42,b:1};return r.F();}`,
		`function F<T>(this:[2]T):T{return this[0];}function result():int64{const xs:[2]int64=[42,1];return xs.F();}`,
		`function F<T extends comparable>(this:Map<string,T>,fallback:T):T{return fallback;}function result():int64{const m=new Map<string,int64>();return m.F(42);}`,
		`function Id(v:int64):int64{return v;}function F<T extends comparable>(this:(v:T)=>T,v:T):T{return this(v);}function result():int64{const f:(v:int64)=>int64=Id;return f.F(42);}`,
		`function F<T>(this:T,v:T=this):T{return v;}function result():int64{const n:int64=42;const f=n.F;return f();}`,
		`function F<T,U>(this:T,v:U):U{return v;}function result():int64{const n:int64=1;const f:(v:int64)=>int64=n.F;return f(42);}`,
		`function F<T>(this:T,v:T=this):T{return v;}function result():int64{const n:int64=42;const f=n.F;const g=f;g?.();return g();}`,
		`function F<T extends comparable>(this:T,v:T=this):T{return v;}function G<T extends comparable>(n:T):T{const f=n.F;const g=():T=>f();return g();}function result():int64{return G(42);}`,
		`function F<T>(this:T,n:int64=1):T{if(n<=0){return this;}return this.F<T>(n-1);}function result():int64{const n:int64=42;return n.F();}`,
		`function F<T>(this:T,v:T):T{return v;}function result():int64{const n:int8=1;return int64(n.F<int8>(42));}`,
		`function F<T,U=string>(this:T,v:U):U{return v;}function result():int64{const n:int64=1;return len(n.F<int64>("x"));}`,
		`function F<T=string>(this:T):T{return this;}function result():int64{const n:int64=42;return n.F();}`,
		`function F<T>(this:T):T{return this;}function result():int64{const f:(self:int64)=>int64=F;return f(42);}`,
		`class A{n:int64;}function F<T>(this:A,v:T):T{return v;}function result():int64{const a=new A(1);return a.F(42);}`,
		// An explicit template argument fixes the parameter type; the receiver
		// then copy-initializes it with an integral conversion, as in C++.
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=42;return int64(n.F<int8>());}`,
		// A bound int64 parameter accepts bool through an integral conversion.
		`function F<T>(this:T,v:T):T{return v;}function result():int64{const n:int64=1;const f=n.F;return f(true);}`,
		genericExtensionSegmentSource(64),
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`function F<T extends integer>(this:T):T{return this;}function result():int64{const s="x";s.F();return 0;}`,
		`function F<T>(this:Array<T>):int64{return len(this);}function result():int64{const n:int64=1;return n.F();}`,
		`function F<T>(this:[2]T):T{return this[0];}function result():int64{const xs:[3]int64=[1,2,3];return xs.F();}`,
		`function F<T extends comparable>(this:{a:T,b:T}):T{return this.a;}function result():int64{const r:{a:int64,b:boolean}={a:1,b:true};return r.F();}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=42;const f:()=>int8=n.F;return 0;}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=42;const f=n.F<int8>;return 0;}`,
		`function F<T,U>(this:T,v:U):U{return v;}function result():int64{const n:int64=1;const f=n.F;return 0;}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=1;const f=n.F;const g=f<int64>;return 0;}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=1;let f=n.F;return 0;}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=1;const f=n.F;return f?.();}`,
		`function F<T>(this:T):T{return this;}function Leak(n:int64):()=>int64{const f=n.F;return f;}function result():int64{return 0;}`,
		`function F<T>(this:T,...xs:Array<T>):int64{return len(xs);}function result():int64{const n:int64=1;const f:(xs:Array<int64>)=>int64=n.F;return 0;}`,
		`function F<T>(this:T,...xs:Array<T>):int64{return len(xs);}function result():int64{const n:int64=1;return n.F?.(2);}`,
		`function F<T>(this:T):T{return this;}function F(this:int64):int64{return this;}function result():int64{const n:int64=42;return n.F();}`,
		`class A{F(v:int64):int64{return v;}}function F<T>(this:A,v:T):T{return v;}function result():int64{return new A().F(42);}`,
		`class A{F(v:int64):int64{return v;}}function F<T>(this:A,v:T):T{return v;}function result():int64{const a=new A();const f:(v:int64)=>int64=a.F;return 0;}`,
		`export function F<T>(this:T):T{return this;}function result():int64{return 0;}`,
		`export c function F<T>(this:T):T{return this;}function result():int64{return 0;}`,
		`function F<T>(this:T,v:T):T{return v;}function result():int64{const n:int64=1;const F:int64=2;return n.F(1);}`,
		genericExtensionSegmentSource(65),
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return append(cases, restConstructionCompilerInputs()...)
}

func testGenericExtensionInputs(t *testing.T) {
	for i, c := range genericExtensionCompilerInputs() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid generic extension accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid generic extension rejected", err)
			}
		})
	}
}
