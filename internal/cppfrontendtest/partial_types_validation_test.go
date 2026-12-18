package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func partialTypesBadSources() []string {
	const pick = `function Pick<P,V>(head:P,value:V):V{return value;}`
	var out []string
	for _, body := range []string{
		`return Pick<int8>(128,1);`,
		`return Pick<int8>(int64(7),1);`,
		`return Pick<int8,int64,boolean>(7,1);`,
		`const f=Pick<int8>;return 0;`,
		`const f:(head:int16,value:int64)=>int64=Pick<int8>;return 0;`,
		`const f:(head:int8,value:int64)=>boolean=Pick<int8>;return 0;`,
		`const f:(value:int64)=>int64=Pick<int8>;return 0;`,
	} {
		out = append(out, pick+`function result():int64{`+body+`}`)
	}
	out = append(out,
		`function F<P,V>(head:P):P{return head;}function result():int64{return int64(F<int8>(7));}`,
		`function F<P,V>(head:P,values:Array<V>):Array<V>{return values;}function result():int64{return len(F<int8>(7,[]));}`,
		`function F<P,V>(head:P,values:Array<V>):Array<V>{return values;}function result():int64{const a:Array<int64>=F<int8>(7,[]);return len(a);}`,
		`function F<P,V>(head:P,a:V,b:V):V{return a;}function result():int64{return F<int8>(7,1,true);}`,
		`function F<P,V extends integer>(head:P,value:V):V{return value;}function result():int64{return F<int8>(7,true)?1:0;}`,
		`function F<P extends unsignedInteger,V>(head:P,value:V):V{return value;}function result():int64{return F<int8>(7,1);}`,
		`function F<P,V=uint8>(head:P,value:V):V{return value;}function result():int64{return int64(F<int8>(7,256));}`,
		`function F<P,V=uint8>(head:P,value:V):V{return value;}function result():int64{const f:(head:int8,value:int64)=>int64=F<int8>;return 0;}`,
		pick+`function Host<V>(value:V):V{const f:(head:int8,value:V)=>V=Pick<int8>;return f(7,value);}function result():int64{return 0;}`,
		`function F<P,V>(head:P,...values:Array<V>):Array<V>{return values;}function result():int64{return len(F<int8>(7));}`,
		`function F<P,V>(head:P,...values:Array<V>):Array<V>{return values;}function result():int64{const a:[1]int64=[1];const b:[1]boolean=[true];return len(F<int8>(7,...a,...b));}`,
	)
	return out
}
func TestCPPFrontendPartialTypesRejections(t *testing.T) {
	for i, s := range partialTypesBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid partial type inference emitted C++", i, err)
		}
	}
	b, err := generateCPPImport(t, partialTypesTypedArraySource(), sourcecompiler.Options{Emit: "cpp"})
	if err != nil || len(b) == 0 {
		t.Fatal("earlier typed operand did not context-type array literal", err)
	}
	if b, err := generateCPPImport(t, partialTypesTypedArraySource(), sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(b) != 0 {
		t.Fatal("partial inference bypassed generic/hosted profile")
	}
}
func TestCPPFrontendPartialTypesCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, partialTypesFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	d = writeSourceModules(t, map[string]string{"main.kirsrc": partialTypesTypedArraySource()})
	cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	for _, s := range partialTypesBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: two valid programs and %d normal failures", len(cases), len(cases)-2)
}
func TestCPPFrontendPartialTypesLegacy(t *testing.T) {
	for _, source := range []string{
		`function F<T>(head:T,copy:T=head):T{return copy;}function result():int64{const f=F<int64>;return f(42);}`,
		`function F<T>(...values:Array<T>):Array<T>{return values;}function result():int64{const f=F<int64>;return len(f(42));}`,
		`function F<P,V>(head:P,...values:Array<V>):Array<V>{return values;}function result():int64{return len(F<int8>(7,42));}`,
	} {
		if b, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(b) == 0 {
			t.Fatal("valid retained callable/partial pack rejected", err)
		}
	}
	testTypeParameterDefaultRejections(t)
	testGenericFunctionValueRejections(t)
	testGenericRestRejections(t)
	TestCPPFrontendFixedRestRejections(t)
}
