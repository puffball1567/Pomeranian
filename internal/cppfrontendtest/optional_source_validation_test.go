package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func optionalSourceSegmentSource(n int) string {
	return `class A{F<T>(head:T,...xs:Array<T>):void{}}function result():int64{new A().F?.(1,` + strings.TrimSuffix(strings.Repeat("1,", n), ",") + `);return 0;}`
}

func optionalSourceCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		`function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{F?.();F?.(1,...[2],3,...[]);return 0;}`,
		`function F<T>(...xs:Array<T>):Array<T>{return xs;}function result():int64{F?.(1,...[2]);F<string>?.();return 0;}`,
		`function F<T=string>(xs:Array<T>=[],...more:Array<T>):Array<T>{return concat(xs,more);}function result():int64{F?.();F<int64>?.([1],2,...[3]);return 0;}`,
		`function F(xs:Array<int64>):void{}function F(...xs:Array<int64>):void{}function result():int64{const xs:Array<int64>=[1];F?.(xs);F?.(...xs);return 0;}`,
		`function F(v:int64):void{}function F(...xs:Array<boolean>):void{}function result():int64{F?.(1);F?.(true);return 0;}`,
		`class A{F(v:int64=42):int64{return v;}}function result():int64{new A().F?.();return 0;}`,
		`class A{F<T>(v:T,copy:T=v):T{return copy;}}function result():int64{new A().F?.(42);new A()["F"]<string>?.("x");return 0;}`,
		`class A{F<T=string>(...xs:Array<T>):Array<T>{return xs;}}function result():int64{new A().F?.();new A().F?.(1,2);return 0;}`,
		`class A{base:int64;F(v:int64=this.base,...xs:Array<int64>):void{}}function result():int64{new A(42).F?.();return 0;}`,
		`class A{F(xs:Array<int64>):void{}F(...xs:Array<int64>):void{}}function result():int64{const a=new A();const xs:Array<int64>=[1];a.F?.(xs);a.F?.(...xs);return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{type Local=A;Local["F"]?.(1,...[2]);return 0;}`,
		`class A{static F<T=string>(...xs:Array<T>):Array<T>{return xs;}}function result():int64{A.F?.();A.F<int64>?.(1);return 0;}`,
		`class A{static F(xs:Array<int64>):void{}static F(...xs:Array<int64>):void{}}function result():int64{const xs:Array<int64>=[1];A.F?.(xs);A.F?.(...xs);return 0;}`,
		`function F(this:int64,v:int64=this,...xs:Array<int64>):void{}function result():int64{const n:int64=42;n.F?.();n.F?.(1,...[2]);return 0;}`,
		`function F<T>(this:T,v:T=this,...xs:Array<T>):Array<T>{return [this,v,...xs];}function result():int64{const n:int64=42;n.F?.();n.F<int64>?.(1,...[2]);return 0;}`,
		`function F<T extends comparable>(this:Array<T>,...xs:Array<T>):Array<T>{return concat(this,xs);}function result():int64{const xs:Array<int64>=[1];xs.F?.(...xs);return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{const a=new A();const n:int64=42;const f=():void=>a.F?.(n);f();return 0;}`,
		`function Use(v:int64):void{}class A{action:(v:int64)=>void;get computed():(v:int64)=>void{return this.action;}}function result():int64{const a=new A(Use);a.action?.(1);a.computed?.(2);new A(null).computed?.(3);return 0;}`,
		optionalSourceSegmentSource(64),
	} {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range []string{
		`function F(...xs:Array<int64>):void{}function result():int64{F?.(true);return 0;}`,
		`function F<T>(...xs:Array<T>):void{}function result():int64{F?.(1,true);return 0;}`,
		`function F<T>(...xs:Array<T>):void{}function result():int64{F?.();return 0;}`,
		`function F(head:int64,...xs:Array<int64>):void{}function result():int64{F?.(...[1]);return 0;}`,
		`function F(v:int64=1):void{}function F(...xs:Array<int64>):void{}function result():int64{F?.();return 0;}`,
		`function F(...xs:Array<int64>):void{}function result():int64{const f=F;const escape=[f];return 0;}`,
		`function F(...xs:Array<int64>):void{}function result():int64{return F?.(1);}`,
		`class A{F(...xs:Array<uint8>):void{}}function result():int64{new A().F?.(256);return 0;}`,
		`class A{F(head:int64,...xs:Array<int64>):void{}}function result():int64{new A().F?.(...[1]);return 0;}`,
		`class A{F(...xs:Array<int64>):void{}}function result():int64{const xs:Array<boolean>=[true];new A().F?.(...xs);return 0;}`,
		`class A{F(...xs:Array<int64>):void{}}function result():int64{const f=new A().F;const escape=[f];return 0;}`,
		`class A{F<T extends integer>(v:T):void{}}function result():int64{new A().F?.("x");return 0;}`,
		`class A{F(v:int64):void{}F(...xs:Array<int64>):void{}}function result():int64{new A().F?.(1);return 0;}`,
		`class A{F<T>(v:T):T{return v;}}function result():int64{return new A().F?.(1);}`,
		`class A{F(v:int64):void{}}function result():int64{new A().F<int64>?.(1);return 0;}`,
		`class A{static F<T>(...xs:Array<T>):void{}}function result():int64{A.F?.();return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{type Local=A;const Local=1;Local.F?.(1);return 0;}`,
		`class A{static F(...xs:Array<int64>):void{}}function result():int64{const f=A.F;const escape=[f];return 0;}`,
		`class A{action:(v:int64)=>void;}function result():int64{new A(null).action?.(...[1]);return 0;}`,
		`class A{get action():(v:int64)=>void{return null;}}function result():int64{new A().action<int64>?.(1);return 0;}`,
		`function F<T>(this:T):T{return this;}function result():int64{const n:int64=1;const F:int64=2;n.F?.();return 0;}`,
		optionalSourceSegmentSource(65),
	} {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	cases = append(cases, restMethodCompilerInputs()...)
	cases = append(cases, optionalKnownCompilerInputs()...)
	all := genericOptionalCompilerInputs()
	return append(cases, all[:len(all)-len(capturedOptionalCompilerInputs())]...)
}

func testOptionalSourceInputs(t *testing.T) {
	for i, c := range optionalSourceCompilerInputs() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid optional source call accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid optional source call rejected", err)
			}
		})
	}
}
