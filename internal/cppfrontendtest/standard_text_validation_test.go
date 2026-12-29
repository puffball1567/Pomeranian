package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

type standardTextCompilerInput struct {
	path   string
	reject bool
}

func standardTextRejectedSources() []string {
	var out []string
	for _, body := range []string{`trimAscii(1);`, `trimAscii();`, `trimAscii("x","y");`, `trimAscii<int64>("x");`, `split("x");`, `split(1,"x");`, `splitN("x",",",[2]);`, `splitN("x",",","2");`, `splitN("x",",",{n:2});`, `splitN("x",",",1,2);`, `cut("x",1);`, `stripSuffix("x",true);`, `isBlankAscii(false);`, `asciiSpace(uint8(32));`} {
		out = append(out, standardTextImports+`function result():int64{`+body+`return 0;}`)
	}
	for _, declaration := range []string{
		`import {asciiSpace} from "std/text";`,
		`import {repeat} from "std/text";`,
		`import {trimAscii} from "std/Text";`,
		`import {trimAscii} from "std/text/../numeric";`,
		`import {trimAscii} from "std/text";function trimAscii(value:string):string{return value;}`,
		`import {trimAscii as x,trimAscii as x} from "std/text";`,
	} {
		out = append(out, declaration+`function result():int64{return 0;}`)
	}
	return out
}

func standardTextCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	files := map[string]string{
		"valid.kirsrc":   standardTextSource,
		"aliases.kirsrc": `import {trimAscii as trim,splitN} from "std/text";function result():int64{const parts=splitN(trim(" a,b "),",",2);return len(arrayRead(parts,0).value);}`,
	}
	for i, source := range standardTextRejectedSources() {
		files[fmt.Sprintf("bad-%d.kirsrc", i)] = source
	}
	dir := writeSourceModules(t, files)
	inputs := []standardTextCompilerInput{{filepath.Join(dir, "valid.kirsrc"), false}, {filepath.Join(dir, "aliases.kirsrc"), false}}
	for i := range standardTextRejectedSources() {
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, fmt.Sprintf("bad-%d.kirsrc", i)), true})
	}
	return inputs
}

func testStandardTextRejections(t *testing.T) {
	for i, c := range standardTextCompilerInputs(t) {
		if !c.reject {
			continue
		}
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid text import/call accepted", i, err)
		}
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": standardTextSource})
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil)
	if err == nil || len(out) != 0 {
		t.Fatal("hosted text storage bypassed freestanding profile")
	}
}

func testStandardTextCompilerMemory(t *testing.T) {
	inputs := standardTextCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d source-file loader/standard-module compiler inputs, accepted KIR and rejected diagnostics compared to the ordinary compiler", len(inputs))
}
