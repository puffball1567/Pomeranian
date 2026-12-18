package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func arrayMethodCallbackBadSources() []string {
	return []string{
		`class H{n:int64;F(v:int64):int64{return v;}F(v:int64,i:int64):int64{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F(v:int64):int64{return v;}F(v:int64,i:int64):boolean{return true;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return every(xs,h.F)?1:0;}`,
		`class H{n:int64;F(v:uint8):uint8{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F(v:int64,i:uint8):int64{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F<T,U>(v:T):Array<U>{return [];}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F<T extends integer>(v:T):T{return v;}}function result():int64{const h=new H(0);const xs:Array<boolean>=[true];return len(map(xs,h.F));}`,
		`class H{n:int64;F<P,T=uint8>(v:T):T{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F<int8>));}`,
		`class H{n:int64;F(...v:Array<int64>):Array<int64>{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F(a:uint8,v:int64):uint8{return a;}F(a:uint64,v:int64):uint64{return a;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return int64(reduce(xs,h.F,int64(7)));}`,
		`class H{n:int64;F(a:uint8,v:int64):uint8{return a;}F(a:int64,v:string):int64{return a;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return int64(reduce(xs,h.F,256));}`,
		`function F(this:string,v:int64):int64{return v;}function result():int64{const F=7;const text="x";const xs:Array<int64>=[1];return len(map(xs,text.F));}`,
		`function F<T>(this:Array<T>,v:T):T{return v;}function result():int64{const text:Array<string>=["x"];const xs:Array<int64>=[1];return len(map(xs,text.F));}`,
		`function F(this:Box<int64>,v:int64):int64{return v;}function result():int64{const owner:Box<int64>=box(1);const xs:Array<int64>=[1];return len(map(xs,owner.F));}`,
		`class H{n:int64;get F():(v:int64)=>int64{return null;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`function F(v:int64):int64{return v;}function result():int64{const h={F:F};const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F(v:int64):void{}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F));}`,
		`class H{n:int64;F(a:int64,v:int64):boolean{return true;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return reduce(xs,h.F,0)?1:0;}`,
		`class H{n:int64;F<T>(v:T):T{return v;}}function result():int64{const h=new H(0);const f=h.F;return 0;}`,
		`class H{n:int64;F(v:int64):int64{return v;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(map(xs,h.F<uint8>));}`,
		`class H{n:int64;F(a:Array<int64>,v:int64):Array<int64>{return a;}F(a:Array<string>,v:int64):Array<string>{return a;}}function result():int64{const h=new H(0);const xs:Array<int64>=[1];return len(reduce(xs,h.F,[]));}`,
		`class H{n:int64;F<T>(v:T):T{return v;}}function Forward<T>(v:T):Array<T>{const h=new H(0);const xs:Array<T>=[v];return map(xs,h.F);}function result():int64{return 0;}`,
	}
}
func TestCPPFrontendArrayMethodCallbacksRejections(t *testing.T) {
	for i, s := range arrayMethodCallbackBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid method callback emitted C++", i, err)
		}
	}
}
func TestCPPFrontendArrayMethodCallbacksLegacy(t *testing.T) {
	TestCPPFrontendArrayCallbackOverloadsTransport(t)
	TestCPPFrontendArrayCallbackOverloadsLegacy(t)
	TestCPPFrontendArrayCallbackOverloadsRejections(t)
	TestCPPFrontendArrayCallbackInferenceTransport(t)
}
func TestCPPFrontendArrayMethodCallbacksCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, arrayMethodCallbackFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range []string{arrayMethodCallbackShapes, arrayMethodCallbackEffects} {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, s := range arrayMethodCallbackBadSources() {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: three valid and %d normal rejections", len(cases), len(cases)-3)
}
