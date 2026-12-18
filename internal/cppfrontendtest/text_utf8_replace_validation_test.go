package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func utf8ReplaceBadSources() []string {
	bodies := []string{
		`"x".replaceUtf8();`,
		`"x".replaceUtf8("x");`,
		`"x".replaceUtf8("x","y",0);`,
		`"x".replaceUtf8(false,"y");`,
		`"x".replaceAllUtf8("x",0);`,
		`"x".replaceAllUtf8("x",["y"]);`,
		`"x".replaceAllUtf8<string>("x","y");`,
		`"x".replaceUtf8?.("x","y");`,
		`const f="x".replaceAllUtf8;`,
		`const a:Array<string>=["x"];a.replaceUtf8("x","y");`,
		`const value:string="x".replaceUtf8("x","y");`,
		`const value:{ok:boolean,value:Array<string>}="x".replaceAllUtf8("x","y");`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, "function result():int64{"+body+"return 0;}")
	}
	return sources
}

func TestCPPFrontendTextUTF8ReplaceRejections(t *testing.T) {
	for i, source := range utf8ReplaceBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid UTF-8 replacement accepted", i, err)
		}
	}
}

func TestCPPFrontendTextUTF8ReplaceCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(utf8ReplaceFiles(), false)
	add(map[string]string{"main.kirsrc": utf8ReplaceEffects}, false)
	for _, source := range utf8ReplaceBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs including %d normal rejections", len(cases), len(cases)-2)
}
