package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func utf8SearchBadSources() []string {
	bodies := []string{
		`"x".indexOfUtf8();`,
		`"x".indexOfUtf8("x",0);`,
		`"x".indexOfUtf8(uint32(65));`,
		`"x".lastIndexOfUtf8(true);`,
		`"x".lastIndexOfUtf8(["x"]);`,
		`"x".lastIndexOfUtf8("x",0);`,
		`const n:int64="x".indexOfUtf8("x");`,
		`const n:{ok:boolean,value:uint32}="x".lastIndexOfUtf8("x");`,
		`"x".indexOfUtf8<string>("x");`,
		`const f="x".lastIndexOfUtf8;`,
		`"x".lastIndexOfUtf8?.("x");`,
		`const xs:Array<string>=["x"];xs.indexOfUtf8("x");`,
	}
	var cases []string
	for _, body := range bodies {
		cases = append(cases, `function result():int64{`+body+`return 0;}`)
	}
	return cases
}

func TestCPPFrontendTextUTF8SearchRejections(t *testing.T) {
	for i, source := range utf8SearchBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid UTF-8 search accepted", i, err)
		}
	}
}

func TestCPPFrontendTextUTF8SearchCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(utf8SearchFiles(), false)
	add(map[string]string{"main.kirsrc": utf8SearchEffects}, false)
	for _, source := range utf8SearchBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs including %d normal rejections", len(cases), len(cases)-2)
}
