package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"testing"
)

func instanceGenericCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`class A{F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{return new A().F(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return int64(new A()["F"]<uint8>(255));}`,
		`class A{F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{const a=new A();const f=a.F<int64>;const g=f;g?.(1);return g(42);}`,
		`class A{F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{const a=new A();const f:(v:int64,copy:int64)=>int64=a.F;return f(42);}`,
		`class A{value:int64;F<Z extends integer=uint16>(v:int64=this.value):int64{return v;}}function result():int64{let a=new A(42);const f=a.F;a.value=0;return f();}`,
		`class A{F<T>(v:T,n:int64=2):T{if(n<=0){return v;}return this.F<T>(v,n-1);}}function result():int64{return new A().F(42);}`,
		`class A{F<T=string>(xs:Array<T>=[]):Array<T>{return xs;}}function result():int64{const a=new A();const f=a.F;f?.();return len(a.F<int64>());}`,
		`class A{F<Z extends integer,T=int64>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F<uint16>;return f(42);}`,
		`class A{F<U>(v:U):U{return v;}}function G<T extends comparable>(v:T):T{const a=new A();const f=a.F<T>;const g=f;return g(v);}function result():int64{return G(42);}`,
		`class A{F<U>(v:U):U{return v;}}function G<F extends comparable>(v:F):F{return new A().F<F>(v);}function result():int64{return G(42);}`,
		`class A{value:int64;F<T>(v:T):T{return v;}}function result():int64{type B=A;const a=new B(1);const f=a["F"]<int64>;return f(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F<int64>;const g:(v:int64)=>int64=f;return g(42);}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`class A<T>{}function result():int64{return 0;}`,
		`class A{value:int64;F<T>(v:T):T{this.value=1;return v;}}function result():int64{return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return A.F(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return new A().F<uint8>(256);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F;return 0;}`,
		`class A{F<T extends integer>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F<boolean>;return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F<int64>;const g=f<int64>;return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{let f=new A().F<int64>;return f(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const f=new A().F<int64>;return Apply(f);}function Apply(f:(v:int64)=>int64):int64{return f(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const f=new A().F<int64>;const xs=[f];return 0;}`,
		`class A{F<T>(v:T):T{return v;}F(v:int64):int64{return v;}}function result():int64{return new A().F(42);}`,
		`class A{F(v:int64):int64{return v;}}function result():int64{return new A().F<int64>(42);}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const f:(v:boolean)=>int64=a.F;return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const f=a.F<int64>;const g:(v:boolean)=>int64=f;return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return new A().F?.(42);}`,
		`class A{get f():(v:int64)=>int64{return Identity;}}function Identity(v:int64):int64{return v;}function result():int64{const a=new A();return a.f<int64>(42);}`,
		`function Identity(v:int64):int64{return v;}function Apply(f:(v:int64)=>int64):int64{return f(42);}function result():int64{const r={f:Identity};return Apply(r.f<int64>);}`,
		`function Identity(v:int64):int64{return v;}function result():int64{const r={f:Identity};return r.f<int64>(42);}`,
		`export function F<T>(this:int64,v:T):T{return v;}function result():int64{return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return new A().F(box(1));}`,
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return append(cases, staticGenericCompilerInputs()...)
}

func testInstanceGenericInputs(t *testing.T) {
	for i, c := range instanceGenericCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid instance generic method accepted", err, c.source)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid instance generic method rejected", err)
			}
		}) {
			return
		}
	}
}
