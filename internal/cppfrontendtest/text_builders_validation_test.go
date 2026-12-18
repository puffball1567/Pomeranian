package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func textBuilderRejectedSources() []string {
	var sources []string
	for _, body := range []string{`join();`, `join("text");`, `join([1]);`, `join(["x"],true);`, `join(["x"],",","extra");`, `toLowerAscii(1);`, `toUpperAscii();`, `toLowerAscii("x","y");`, `toUpperAscii<int64>("x");`, `asciiCase("x",true);`, `const words:Array<string>=["x"];words+="x";`, `const value="x";value+="y";`, `let value="x";value+=1;`} {
		sources = append(sources, textBuildersImports+`function result():int64{`+body+`return 0;}`)
	}
	sources = append(sources, `import {asciiCase} from "std/text";function result():int64{return 0;}`)
	return sources
}

func textBuilderCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	files := map[string]string{"valid.kirsrc": textBuildersSource, "append.kirsrc": stringBuilderSource}
	for i, source := range textBuilderRejectedSources() {
		files[fmt.Sprintf("bad-%d.kirsrc", i)] = source
	}
	dir := writeSourceModules(t, files)
	cases := []standardTextCompilerInput{{filepath.Join(dir, "valid.kirsrc"), false}, {filepath.Join(dir, "append.kirsrc"), false}}
	for i := range textBuilderRejectedSources() {
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, fmt.Sprintf("bad-%d.kirsrc", i)), true})
	}
	return cases
}

func testTextBuilderRejections(t *testing.T) {
	for i, c := range textBuilderCompilerInputs(t) {
		if !c.reject {
			continue
		}
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid text builder accepted", i, err)
		}
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": textBuildersSource})
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil)
	if err == nil || len(out) != 0 {
		t.Fatal("hosted builder escaped freestanding restrictions")
	}
}

func testTextBuilderCompilerMemory(t *testing.T) {
	inputs := textBuilderCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d source-file compiler inputs: builders, append/fallback assignments and invalid type/arity/visibility/const cases", len(inputs))
}
