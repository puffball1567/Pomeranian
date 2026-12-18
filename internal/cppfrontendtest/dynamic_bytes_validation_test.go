package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func dynamicBytesBadSources() []string {
	var out []string
	for _, body := range []string{
		`return len(stringToBytes());`,
		`return len(stringToBytes("x","y"));`,
		`return len(stringToBytes(1));`,
		`return len(stringToBytes(true));`,
		`const bytes:Array<uint8>=[1];return len(stringToBytes(bytes));`,
		`const bytes:Array<int8>=[1];return len(stringFromBytes(bytes));`,
		`const bytes:Array<uint16>=[1];return len(stringFromBytes(bytes));`,
		`const bytes:Array<Array<uint8>>=[[1]];return len(stringFromBytes(bytes));`,
		`return len(stringFromBytes([]));`,
		`const bytes:Array<uint8>=[];return len(stringFromBytes<uint8>(bytes));`,
		`const bytes:[1]uint8=stringToBytes("x");return len(bytes);`,
		`const bytes:Array<int8>=stringToBytes("x");return len(bytes);`,
		`const owner=box(stringToBytes("x"));return len(stringFromBytes(owner));`,
	} {
		out = append(out, `function result():int64{`+body+`}`)
	}
	out = append(out,
		`function F<T>(xs:Array<T>):string{return stringFromBytes(xs);}function result():int64{return 0;}`,
		`const bytes=stringToBytes("x");function result():int64{return len(bytes);}`,
	)
	return out
}
func TestCPPFrontendDynamicBytesRejections(t *testing.T) {
	for i, s := range dynamicBytesBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid dynamic byte program emitted C++", i, err)
		}
	}
	TestCPPFrontendStringBytesRejections(t)
	for _, s := range []string{
		`function result():int64{return len(stringToBytes(""));}`,
		`function result():int64{const bytes:Array<uint8>=[];return len(stringFromBytes(bytes));}`,
	} {
		if b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(b) != 0 {
			t.Fatal("dynamic bytes bypassed hosted profile", err)
		}
	}
}
func TestCPPFrontendDynamicBytesCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, dynamicBytesFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range dynamicBytesBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d source graphs: one valid five-module program and %d normal failures", len(cases), len(cases)-1)
}
