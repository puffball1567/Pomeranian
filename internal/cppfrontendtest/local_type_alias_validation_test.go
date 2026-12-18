package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func localAliasCompilerInputs() []compilerMemoryCase {
	var cases []compilerMemoryCase
	for _, source := range []string{
		localAliasNumeric, localAliasNominal,
		`function result():int64{type Number=int64;let n:Number=42;{type Number=uint8;const small:Number=7;n+=int64(small);}return n;}`,
		`function Copy<T extends comparable>(v:T):T{type Item=T;const call=(x:Item):Item=>x;return call(v);}function result():int64{return Copy(42);}`,
		`function result():int64{type Owner=Box<int64>;type View=Ref<int64>;const p:Owner=box(42);const r:View=boxRef(p);return refRead(r).value;}`,
		`function result():int64{type Row={v:Map<string,Array<string>>};const value:Row={v:new Map<string,Array<string>>()};return len(value.v);}`,
		`const N:uint8=2;function result():int64{type Pair=[N]int64;type Count=uint8;type Bytes=[Count(N*8)]uint8;return sizeOf<Pair>()+sizeOf<Bytes>();}`,
		`function Finish<T extends comparable>(value:T):void{}function Use<T extends comparable>(v:T):void{type Item=T;const saved:Item=v;defer Finish<Item>(saved);}function result():int64{Use(42);return 0;}`,
		`class parameterStamp{value:int64;}function result():int64{type Local=parameterStamp;const value:Local=new Local(42);return value.value;}`,
		`class parameter{value:int64;}function result():int64{type Local=parameter;const value:Local=new Local(42);return value.value;}`,
		`function result():int64{type Native=CppObject<"parameter.hpp","parameter::Counter">;return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function result():int64{type A=A;return 0;}`,
		`function result():int64{type A=B;type B=int64;return 0;}`,
		`function result():int64{type A=int64;type A=uint8;return 0;}`,
		`function A():void{type Hidden=int64;}function result():int64{const v:Hidden=0;return v;}`,
		`function result():int64{{type Hidden=int64;}const v:Hidden=0;return v;}`,
		`function result():int64{type A=void;return 0;}`,
		`function result():int64{type A=int64|boolean;return 0;}`,
		`function result():int64{type int64=uint8;return 0;}`,
		`function result():int64{type isize=int64;return 0;}`,
		`type A=int64;function result():int64{type A=uint8;return 0;}`,
		`function F<T>(v:T):void{type T=int64;}function result():int64{return 0;}`,
		`function result():int64{type Row<T>={value:T};return 0;}`,
		`function result():int64{switch(1){case 1:type A=int64;return 0;default:return 1;}}`,
		`function result():int64{type A=uint8;const x:A=256;return int64(x);}`,
		`function result():int64{type A=Map<string,Box<int64>>;return 0;}`,
		`function F<T>(v:T):void{type Row={value:T};const row:Row={value:v};}function result():int64{return 0;}`,
		`function F<T>(v:T):void{type Tables=Array<Map<string,T>>;}function result():int64{return 0;}`,
		`class A{value:int64;}class B{value:int64;}function result():int64{type LocalA=A;type LocalB=B;const value:LocalA=new LocalB(1);return value.value;}`,
		`function result():int64{type Pair=[2]int64;let n=2;type Dynamic=[n]int64;return 0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	var many strings.Builder
	many.WriteString("function result():int64{")
	for i := 0; i < 257; i++ {
		many.WriteString("type Alias" + strconv.Itoa(i) + "=int64;")
	}
	many.WriteString("return 0;}")
	cases = append(cases, compilerMemoryCase{many.String(), true})
	var deep strings.Builder
	deep.WriteString("function result():int64{type Alias0=int64;")
	for i := 1; i < 24; i++ {
		deep.WriteString("type Alias" + strconv.Itoa(i) + "=()=>Alias" + strconv.Itoa(i-1) + ";")
	}
	deep.WriteString("return 0;}")
	cases = append(cases, compilerMemoryCase{deep.String(), true})
	var total strings.Builder
	for i := 0; i < 5; i++ {
		total.WriteString("function Scope" + strconv.Itoa(i) + "():void{")
		for j := 0; j < 205; j++ {
			total.WriteString("type Alias" + strconv.Itoa(j) + "=int64;")
		}
		total.WriteString("}")
	}
	total.WriteString("function result():int64{return 0;}")
	cases = append(cases, compilerMemoryCase{total.String(), true})
	var storage strings.Builder
	storage.WriteString("type Wide={")
	for i := 0; i < 64; i++ {
		storage.WriteString("field" + strconv.Itoa(i) + ":string;")
	}
	storage.WriteString("};")
	for i := 0; i < 3; i++ {
		storage.WriteString("function Scope" + strconv.Itoa(i) + "():void{")
		for j := 0; j < 256; j++ {
			storage.WriteString("type Alias" + strconv.Itoa(j) + "=Wide;")
		}
		storage.WriteString("}")
	}
	storage.WriteString("function result():int64{return 0;}")
	cases = append(cases, compilerMemoryCase{storage.String(), true})
	return cases
}

func testLocalAliasRejections(t *testing.T) {
	for i, c := range localAliasCompilerInputs() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if c.reject {
			if err == nil || len(out) != 0 {
				t.Fatal("invalid local type alias emitted", i, err)
			}
		} else if err != nil || len(out) == 0 {
			t.Fatal("valid local type alias rejected", i, err)
		}
	}
	const hosted = `function result():int64{type Words=Array<string>;const xs:Words=["owned"];return len(xs);}`
	if out, err := generateCPPImport(t, hosted, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("local alias hid hosted storage")
	}
}
