package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func utf8SplitBadSources() []string {
	bodies := []string{
		`"x".splitUtf8();`,
		`"x".splitUtf8("",1);`,
		`"x".splitUtf8(0);`,
		`"x".splitNUtf8("");`,
		`"x".splitNUtf8("",uint64(2));`,
		`"x".splitNUtf8(false,2);`,
		`"x".splitNUtf8("",2,3);`,
		`"x".splitUtf8<string>("");`,
		`"x".splitNUtf8?.("",2);`,
		`const f="x".splitUtf8;`,
		`const parts:Array<string>="x".splitUtf8("");`,
		`const a:Array<string>=["x"];a.splitUtf8("");`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, "function result():int64{"+body+"return 0;}")
	}
	return sources
}

func TestCPPFrontendTextUTF8SplitRejections(t *testing.T) {
	for i, source := range utf8SplitBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid UTF-8 split accepted", i, err)
		}
	}
}

func TestCPPFrontendTextUTF8SplitCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(utf8SplitFiles(), false)
	add(map[string]string{"main.kirsrc": utf8SplitEffects}, false)
	for _, source := range utf8SplitBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs including %d normal rejections", len(cases), len(cases)-2)
}
