package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func restMethodSegmentSource(n int) string {
	return `class A{Count(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const a=new A();return a.Count(` + strings.TrimSuffix(strings.Repeat("1,", n), ",") + `);}`
}

func restMethodCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`class A{static F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{return A.F(1,2);}`,
		`class A{F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{return new A().F();}`,
		`class A{F<T>(v:T,...xs:Array<T>):Array<T>{return [v,...xs];}}function result():int64{const a=new A();return len(a.F(1,2,3));}`,
		`class A{base:int64;F(v:int64=this.base,...xs:Array<int64>):int64{return v+len(xs);}}function result():int64{return new A(42).F();}`,
		`class A{F<T=string>(...xs:Array<T>):Array<T>{return xs;}}function result():int64{return len(new A().F());}`,
		`class A{F(xs:Array<int64>):int64{return len(xs)+1;}F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const a=new A();const xs:Array<int64>=[1,2];return a.F(xs)+a.F(...xs);}`,
		`class A{static F(xs:Array<int64>):int64{return len(xs)+1;}static F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const xs:Array<int64>=[1,2];return A.F(xs)+A.F(...xs);}`,
		`class A{F(xs:Array<int64>):int64{return len(xs);}F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const a=new A();const f:(xs:Array<int64>)=>int64=a.F;const xs:Array<int64>=[1];return f(xs);}`,
		`class A{F<Z extends integer,T=int64>(...xs:Array<T>):int64{const width=sizeOf<Z>();return len(xs);}}function result():int64{return new A().F<uint16>();}`,
		`class A{F(v:int64,copy:int64=v,...xs:Array<int64>):int64{return copy+len(xs);}}function result():int64{const a=new A();const xs:Array<int64>=[1,2];return a.F(42)+a.F(1,2,...[],...xs,3);}`,
		`class A{F(v:int64,...xs:Array<int64>):int64{return v+len(xs);}}function result():int64{const a=new A();const xs:Array<int64>=[1,2];const f=():int64=>a.F(1,...xs);return f();}`,
		restMethodSegmentSource(64),
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`class A{F(...xs:Array<int64>,n:int64):int64{return n;}}function result():int64{return 0;}`,
		`class A{F(...xs:int64):int64{return xs;}}function result():int64{return 0;}`,
		`class A{F(...xs:Array<int64>=[]):int64{return len(xs);}}function result():int64{return 0;}`,
		`class A{constructor(...xs:Array<int64>,n:int64){}}function result():int64{return 0;}`,
		`function F(...this:Array<int64>):int64{return 0;}function result():int64{return 0;}`,
		`class A{F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const f:(xs:Array<int64>)=>int64=new A().F;return 0;}`,
		`class A{static F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const f=A.F;const escape=[f];return 0;}`,
		`class A{F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{return new A().F?.(1);}`,
		`class A{static F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{return A.F?.(1);}`,
		`class A{F(v:int64,...xs:Array<int64>):int64{return v;}}function result():int64{const xs:Array<int64>=[1];return new A().F(...xs);}`,
		`class A{F(v:int64,copy:int64=v,...xs:Array<int64>):int64{return v;}}function result():int64{const xs:Array<int64>=[1];return new A().F(1,...xs);}`,
		`class A{F(...xs:Array<uint8>):int64{return len(xs);}}function result():int64{return new A().F(256);}`,
		`class A{F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const xs:Array<boolean>=[true];return new A().F(...xs);}`,
		`class A{F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{const xs:Array<int64>=[1];return new A().F(xs);}`,
		`class A{F(v:int64):int64{return v;}F(...xs:Array<int64>):int64{return len(xs);}}function result():int64{return new A().F(1);}`,
		`class A{F<T>(...xs:Array<T>):int64{return len(xs);}F(v:int64):int64{return v;}}function result():int64{return new A().F(42);}`,
		`class A{base:int64;F(...xs:Array<int64>):int64{this.base=1;return len(xs);}}function result():int64{return 0;}`,
		restMethodSegmentSource(65),
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	for _, source := range restDefaultsFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	for _, source := range restDefaultsFrontendConversions() {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	all := instanceGenericCompilerInputs()
	return append(cases, all[:len(all)-len(staticGenericCompilerInputs())]...)
}

func testRestMethodInputs(t *testing.T) {
	for i, c := range restMethodCompilerInputs() {
		if !t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid rest method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid rest method rejected", err)
			}
		}) {
			return
		}
	}
}
