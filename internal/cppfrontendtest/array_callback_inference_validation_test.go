package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func arrayCallbackInferenceBadSources() []string {
	return []string{
		`function F<T,U>(v:T):Array<U>{return [];}function result():int64{const xs:Array<int64>=[1];const out:Array<Array<int64>>=map(xs,F);return len(out);}`,
		`function F<T extends integer>(v:T):T{return v;}function result():int64{const xs:Array<boolean>=[true];return len(map(xs,F));}`,
		`function F<T>(v:T):T{return v;}function result():int64{const xs:Array<boolean>=[true];return len(map(xs,F<int64>));}`,
		`function F<P,T=uint8>(v:T):T{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F<int8>));}`,
		`function F<T>(v:T,i:T):T{return v;}function result():int64{const xs:Array<uint8>=[1];return len(map(xs,F));}`,
		`function F<T,I extends unsignedInteger>(v:T,i:I):T{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F<T>(a:T,b:T,c:T):T{return a;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F<T>(v:T):int64{return 1;}function result():int64{const xs:Array<int64>=[1];return len(filter(xs,F));}`,
		`function F<T>(v:T):T{return v;}function result():int64{const xs:Array<int64>=[1];return len(flatMap(xs,F));}`,
		`function F<T>(v:T):T{return v;}function result():int64{const xs:Array<int64>=[1];forEach(xs,F);return 0;}`,
		`function F<A,T>(a:A,v:T):T{return v;}function result():int64{const xs:Array<string>=["a"];return int64(reduce(xs,F,0));}`,
		`function F<T>(a:T,v:T):T{return v;}function result():int64{const xs:Array<uint8>=[1];return int64(reduce(xs,F,256));}`,
		`function F<A,T>(a:A,v:T):A{return a;}function result():int64{const xs:Array<int64>=[1];return len(reduce(xs,F,[]));}`,
		`function F<T>(v:T):T{return v;}function G<T>(xs:Array<T>):Array<T>{return map(xs,F);}function result():int64{return 0;}`,
		`function F<T>(...v:Array<T>):Array<T>{return v;}function result():int64{const xs:Array<int64>=[1];return len(map(xs,F));}`,
		`function F<T>(a:T,b:T):boolean{return true;}function result():int64{const xs:Array<int64>=[1];return len(toSorted(xs,F));}`,
		`function F<T>(v:T):T{return v;}function result():int64{const f=F;const xs:Array<int64>=[1];return len(map(xs,f));}`,
		`function F<T,U>(a:T,v:T):T{return v;}function result():int64{const xs:Array<int64>=[1];return reduce(xs,F,0);}`,
	}
}
func TestCPPFrontendArrayCallbackInferenceRejections(t *testing.T) {
	for i, s := range arrayCallbackInferenceBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid algorithm callback emitted C++", i, err)
		}
	}
}

func TestCPPFrontendArrayCallbackInferenceLegacy(t *testing.T) {
	TestCPPFrontendPartialTypesLegacy(t)
	for i, c := range genericCollectionCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid legacy collection callback accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid legacy collection callback rejected", i, err, diag)
		}
	}
}
func TestCPPFrontendArrayCallbackInferenceCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, arrayCallbackInferenceFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	d = writeSourceModules(t, map[string]string{"main.kirsrc": arrayCallbackInferenceShapes})
	cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	for _, s := range arrayCallbackInferenceBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: two valid plus %d normal rejections", len(cases), len(cases)-2)
}
