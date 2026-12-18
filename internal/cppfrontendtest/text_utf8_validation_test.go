package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func textUTF8BadSources() []string {
	var out []string
	for _, method := range []string{"isValidUtf8", "countUtf8CodePoints", "decodeUtf8"} {
		for _, body := range []string{`"x".$M(1);`, `"x".$M<uint32>();`, `const f="x".$M;`, `"x".$M?.();`, `const a:Array<uint32>=[65];a.$M();`} {
			out = append(out, `function result():int64{`+strings.ReplaceAll(body, "$M", method)+`return 0;}`)
		}
	}
	for _, body := range []string{`const a:Array<int64>=[65];a.encodeUtf8();`, `const a:Array<uint16>=[65];a.encodeUtf8();`, `"x".encodeUtf8();`, `const a:[1]uint32=[65];a.encodeUtf8(1);`, `const a:[1]uint32=[65];a.encodeUtf8<uint32>();`, `const a:[1]uint32=[65];const f=a.encodeUtf8;`, `const x:string="x".decodeUtf8();`, `const x:{ok:boolean,value:string}="x".countUtf8CodePoints();`} {
		out = append(out, `function result():int64{`+body+`return 0;}`)
	}
	return out
}
func TestCPPFrontendTextUTF8Rejections(t *testing.T) {
	for i, s := range textUTF8BadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid UTF-8 API emitted C++", i, err)
		}
	}
}
func TestCPPFrontendTextUTF8CompilerMemory(t *testing.T) {
	d := writeSourceModules(t, textUTF8Files())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range []string{textUTF8Shapes, textUTF8Effects} {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, s := range textUTF8BadSources() {
		d = writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: three valid and %d normal rejections", len(cases), len(cases)-3)
}
