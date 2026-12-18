package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func arrayCallbackOverloadBadSources() []string {
	return []string{
		`function F(v:int64):int64{return v;}function F(v:int64,i:int64):int64{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F(v:int64):int64{return v;}function F(v:int64,i:int64):boolean{return true;}function result():int64{const xs:Array<int64>=[1];return every(xs,F)?1:0;}`,
		`function F(v:int64):int64{return v;}function F(v:string):string{return v;}function result():int64{const xs:Array<uint8>=[1];return len(map(xs,F));}`,
		`function F(v:int64,i:uint8):int64{return v;}function F(v:string,i:int64):string{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F(a:int64,b:int64):boolean{return true;}function F(a:string,b:string):int64{return 0;}function result():int64{const xs:Array<int64>=[1];return len(toSorted(xs,F));}`,
		`function F(...v:Array<int64>):Array<int64>{return v;}function F(v:string):string{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F(v:int64):int64{return v;}function F(v:string):string{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F<int64>));}`,
		`function F(a:int8,v:int64):int8{return a;}function F(a:uint8,v:int64):uint8{return a;}function result():int64{const xs:Array<int64>=[1];return int64(reduce(xs,F,7));}`,
		`function F(a:uint8,v:int64):uint8{return a;}function F(a:uint64,v:int64):uint64{return a;}function result():int64{const xs:Array<int64>=[1];return int64(reduce(xs,F,int64(7)));}`,
		`function F(a:uint8,v:int64):uint8{return a;}function F(a:int64,v:string):int64{return a;}function result():int64{const xs:Array<int64>=[1];return int64(reduce(xs,F,256));}`,
		`function F(a:int64,v:int64):boolean{return true;}function F(a:string,v:string):string{return a;}function result():int64{const xs:Array<int64>=[1];return reduce(xs,F,0)?1:0;}`,
		`class A{static F<T,U>(v:T):Array<U>{return [];}}function result():int64{const xs:Array<int64>=[1];return len(map(xs,A.F));}`,
		`class A{static F<T extends integer>(v:T):T{return v;}}function result():int64{const xs:Array<boolean>=[true];return len(map(xs,A.F));}`,
		`class A{static F<P,T=uint8>(v:T):T{return v;}}function result():int64{const xs:Array<int64>=[1];return len(map(xs,A.F<int8>));}`,
		`class A{static F<T>(v:T):T{return v;}}function result():int64{const A=1;const xs:Array<int64>=[1];return len(map(xs,A.F));}`,
		`class A{static F(v:int64):int64{return v;}static F(v:int64,i:int64):int64{return v;}}function result():int64{const xs:Array<int64>=[1];return len(map(xs,A.F));}`,
		`class A{static get f():(v:int64)=>int64{return null;}}function result():int64{const xs:Array<int64>=[1];return len(map(xs,A.f));}`,
		`function F<T>(v:T):T{return v;}function F(v:string):string{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F(a:Array<int64>,v:int64):Array<int64>{return a;}function F(a:Array<string>,v:int64):Array<string>{return a;}function result():int64{const xs:Array<int64>=[1];return len(reduce(xs,F,[]));}`,
		`function F(v:int64):int64{return v;}function F(v:string):string{return v;}function result():int64{const F=7;const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F(v:int64):int64{return v;}function F(v:string):string{return v;}function result():int64{const f=F;return 0;}`,
	}
}
func TestCPPFrontendArrayCallbackOverloadsRejections(t *testing.T) {
	for i, s := range arrayCallbackOverloadBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid callback overload emitted C++", i, err)
		}
	}
}
func TestCPPFrontendArrayCallbackOverloadsLegacy(t *testing.T) {
	files := moduleOverloadFiles(false)
	files["main.kirsrc"] = `import * as API from "./core.kirsrc";function result():int64{const f:(value:int64)=>int64=API.Pick;return f();}`
	standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	TestCPPFrontendArrayCallbackInferenceLegacy(t)
	TestCPPFrontendArrayCallbackInferenceRejections(t)
	testModuleOverloadRejections(t)
}
func TestCPPFrontendArrayCallbackOverloadsCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, arrayCallbackOverloadFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, source := range []string{arrayCallbackOverloadsShapes, arrayCallbackOverloadsEffects} {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, s := range arrayCallbackOverloadBadSources() {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: three valid and %d normal rejections", len(cases), len(cases)-3)
}
