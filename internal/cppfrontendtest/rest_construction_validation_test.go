package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func restConstructionSegmentSource(n int, constructor bool) string {
	args := strings.TrimSuffix(strings.Repeat("1,", n), ",")
	if constructor {
		return `class A{n:int64;constructor(...xs:Array<int64>){this.n=len(xs);}}function result():int64{return new A(` + args + `).n;}`
	}
	return `function Count(this:int64,...xs:Array<int64>):int64{return this+len(xs);}function result():int64{const a:int64=1;return a.Count(` + args + `);}`
}

func restConstructionCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`class A{n:int64;constructor(...xs:Array<int64>){this.n=len(xs);}}function result():int64{return new A().n;}`,
		`class A{xs:Array<string>;constructor(...xs:Array<string>){this.xs=xs;}}function result():int64{return len(new A("a",...["b"]).xs);}`,
		`class A{n:int64;constructor(n:int64=42,...xs:Array<int64>){this.n=n+len(xs);}}function result():int64{return new A().n;}`,
		`class A{n:int64;constructor(n:int64,m:int64=n,...xs:Array<int64>){this.n=m+len(xs);}}function result():int64{return new A(42).n;}`,
		`class A{n:int64;constructor(xs:Array<int64>){this.n=100+len(xs);}constructor(...xs:Array<int64>){this.n=len(xs);}}function result():int64{const xs:Array<int64>=[1];return new A(xs).n+new A(...xs).n;}`,
		`class A{xs:Array<int64>;constructor(n:int64,...xs:Array<int64>){if(n<0){this.xs=xs;return;}this.xs=[n,...xs];}}function result():int64{return len(new A(-1,2,3).xs);}`,
		`class A{xs:Array<int64>;constructor(n:int64,...xs:Array<int64>){if(n<0){this.xs=xs;}else{const m=n+1;this.xs=[m,...xs];}}}function result():int64{return len(new A(1,2,3).xs);}`,
		`class A{n:int64;constructor(...xs:Array<int64>){this.n=0;for(const n of xs){this.n+=n;}}}function result():int64{return new A(1,2).n;}`,
		`class A{n:int64;constructor(public readonly base:int64=7,...xs:Array<int64>){this.n=this.base+len(xs);}}function result():int64{return new A().n;}`,
		`class A{n:int64;constructor(...xs:Array<int64>){this.n=len(xs);}}function result():int64{type B=A;const make=():A=>new B(1,2);return make().n;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this+len(xs);}function result():int64{const n:int64=40;return n.F(1,2);}`,
		`function F(this:string,v:string=this,...xs:Array<string>):string{return this+v;}function result():int64{const s="x";return len(s.F());}`,
		`type R={n:int64};function F(this:R,...xs:Array<int64>):int64{return this.n+len(xs);}function result():int64{const r:R={n:40};return r.F(1,2);}`,
		`function F(this:Array<int64>,...xs:Array<int64>):int64{return len(this)+len(xs);}function result():int64{const xs:Array<int64>=[1,2];return xs.F(...xs);}`,
		`function F(this:int64,xs:Array<int64>):int64{return this+len(xs);}function F(this:int64,...xs:Array<int64>):int64{return this+len(xs);}function result():int64{const n:int64=1;const xs:Array<int64>=[1];const f:(xs:Array<int64>)=>int64=n.F;return f(xs)+n.F(...xs);}`,
		`function F(this:int64,...xs:Array<int64>):void{}function result():int64{const n:int64=1;const run=():void=>n.F(2,3);run();return 42;}`,
		restConstructionSegmentSource(64, true), restConstructionSegmentSource(64, false),
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`class A{constructor(...xs:Array<int64>,n:int64){}}function result():int64{return 0;}`,
		`class A{constructor(...xs:int64){}}function result():int64{return 0;}`,
		`class A{constructor(...xs:Array<int64>=[]){}}function result():int64{return 0;}`,
		`class A{constructor(public ...xs:Array<int64>){}}function result():int64{return 0;}`,
		`class A{n:int64;constructor(...xs:Array<int64>){}}function result():int64{return 0;}`,
		`class A{n:int64;constructor(...xs:Array<int64>){if(len(xs)>0){this.n=1;}}}function result():int64{return 0;}`,
		`class A{n:int64;constructor(...xs:Array<int64>){this.n=this.n;}}function result():int64{return 0;}`,
		`class A{constructor(...xs:Array<uint8>){}}function result():int64{new A(256);return 0;}`,
		`class A{constructor(...xs:Array<int64>){}}function result():int64{const xs:Array<boolean>=[true];new A(...xs);return 0;}`,
		`class A{constructor(n:int64,...xs:Array<int64>){}}function result():int64{new A(...[1]);return 0;}`,
		`class A{constructor(n:int64,m:int64=n,...xs:Array<int64>){}}function result():int64{new A(1,...[2]);return 0;}`,
		`class A{constructor(n:int64){}constructor(...xs:Array<int64>){}}function result():int64{new A(1);return 0;}`,
		`class A{constructor(...xs:Array<int64>){}constructor(...ys:Array<int64>){}}function result():int64{return 0;}`,
		`function F(...this:Array<int64>):int64{return 0;}function result():int64{return 0;}`,
		`function F(this:int64,...xs:Array<int64>,n:int64):int64{return n;}function result():int64{return 0;}`,
		`function F(this:int64,...xs:Array<int64>=[]):int64{return this;}function result():int64{return 0;}`,
		`export function F<T>(this:T,...xs:Array<T>):T{return this;}function result():int64{return 0;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this;}function result():int64{const a:int64=1;const f:(xs:Array<int64>)=>int64=a.F;return 0;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this;}function result():int64{const a:int64=1;return a.F?.(2);}`,
		`function F(this:int64,...xs:Array<uint8>):int64{return this;}function result():int64{const a:int64=1;return a.F(256);}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this;}function result():int64{const a:int64=1;const xs:Array<boolean>=[true];return a.F(...xs);}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this;}function result():int64{const a:int64=1;const F:int64=2;return a.F();}`,
		restConstructionSegmentSource(65, true), restConstructionSegmentSource(65, false),
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	return append(cases, restMethodCompilerInputs()...)
}

func testRestConstructionInputs(t *testing.T) {
	for i, c := range restConstructionCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid rest constructor/extension accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid rest constructor/extension rejected", err)
			}
		}) {
			return
		}
	}
}
