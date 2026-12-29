package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func fixedRestBadSources() []string {
	const gather = `function Gather<T>(...xs:Array<T>):Array<T>{return xs;}`
	const dispatch = `function Dispatch(...xs:Array<int64>):int64{return len(xs);}function Dispatch(...xs:Array<string>):int64{return len(xs);}`
	var out []string
	for _, body := range []string{
		`return len(Gather(...[]));`,
		`const a:[1]int8=[1];const b:[1]uint8=[1];return len(Gather(...a,...b));`,
		`const a:[1]int8=[1];return len(Gather<int64>(...a));`,
		`const a:[0]int8=[];const b:[0]uint8=[];return len(Gather(...a,...b));`,
		`const a:[1]boolean=[true];return len(Gather(...a,1));`,
		`return len(Gather(...1));`,
		`const a:[1]int64=[1];return len(Gather(...a,"invalid"));`,
	} {
		out = append(out, gather+`function result():int64{`+body+`}`)
	}
	for _, body := range []string{
		`return Dispatch(...[]);`,
		`return Dispatch();`,
		`const a:[1]uint64=[1];return Dispatch(...a);`,
		`const a:[0]boolean=[];return Dispatch(...a);`,
		`const a:[1]int64=[1];const b:[1]string=["x"];return Dispatch(...a,...b);`,
		`return Dispatch(...1);`,
	} {
		out = append(out, dispatch+`function result():int64{`+body+`}`)
	}
	out = append(out,
		`function F<T extends signedInteger>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const xs:[1]uint64=[1];return len(F(...xs));}`,
		`function F<T>(xs:[0]T):Array<T>{return Gather(...xs);}`+gather+`function result():int64{return 0;}`,
		`function F(n:int64,...xs:Array<int64>):int64{return n;}function result():int64{const xs:[1]int64=[1];return F(...xs);}`,
		`function F(x:int64):int64{return x;}function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{return F(1);}`,
	)
	return out
}
func TestCPPFrontendFixedRestRejections(t *testing.T) {
	for i, s := range fixedRestBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid fixed rest emitted C++", i, err)
		}
	}
}
func TestCPPFrontendFixedRestCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, fixedRestFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range fixedRestBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d project graphs: valid fixed-spread module program and %d normal failures", len(cases), len(cases)-1)
}
func TestCPPFrontendFixedRestFreestanding(t *testing.T) {
	for _, source := range []string{
		`function F<T>(...xs:Array<T>):Array<T>{return xs;}function result():int64{const xs:[0]int64=[];return len(F(...xs));}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{const xs:[1]int64=[42];return F(...xs);}`,
	} {
		b, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(b) != 0 {
			t.Fatal("fixed rest bypassed hosted packing", err)
		}
	}
}
