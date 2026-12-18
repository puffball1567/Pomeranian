package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func utf8AccessBadSources() []string {
	bodies := []string{
		`"x".utf8CodePointAt();`,
		`"x".utf8CodePointAt(0,1);`,
		`"x".utf8CodePointAt(uint64(0));`,
		`"x".utf8CodePointAt(true);`,
		`"x".sliceUtf8CodePoints(0);`,
		`"x".sliceUtf8CodePoints(0,1,2);`,
		`"x".sliceUtf8CodePoints(0,int32(1));`,
		`"x".sliceUtf8CodePoints("0",1);`,
		`const n:string="x".sliceUtf8CodePoints(0,1);`,
		`const n:{ok:boolean,value:int64}="x".utf8CodePointAt(0);`,
		`"x".utf8CodePointAt<int64>(0);`,
		`const f="x".sliceUtf8CodePoints;`,
		`"x".sliceUtf8CodePoints?.(0,1);`,
		`const xs:Array<string>=["x"];xs.sliceUtf8CodePoints(0,1);`,
	}
	var cases []string
	for _, body := range bodies {
		cases = append(cases, `function result():int64{`+body+`return 0;}`)
	}
	return cases
}

func TestCPPFrontendTextUTF8AccessRejections(t *testing.T) {
	for i, source := range utf8AccessBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid UTF-8 access accepted", i, err)
		}
	}
}

func TestCPPFrontendTextUTF8AccessCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(utf8AccessFiles(), false)
	add(map[string]string{"main.kirsrc": utf8AccessEffects}, false)
	for _, source := range utf8AccessBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs including %d normal rejections", len(cases), len(cases)-2)
}
