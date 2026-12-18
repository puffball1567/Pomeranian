package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendStarModuleExports(t *testing.T) {
	if !t.Run("Transport", testStarModuleExportTransport) || !t.Run("Rejections", testStarModuleExportRejections) {
		return
	}
	ok := true
	for _, first := range []bool{true, false} {
		ok = t.Run(fmt.Sprintf("MatrixExplicitFirst%t", first), func(t *testing.T) { checkModuleReexportMatrix(t, starModuleExportFiles(first)) }) && ok
	}
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, starModuleExportFiles(false))
		for _, name := range []string{"SourceMessage", "OtherWidth", "asciiSpace"} {
			if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
				t.Fatal("wildcard leaked private/native public names", name)
			}
		}
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		dir := writeSourceModules(t, starModuleExportFreestandingFiles())
		cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2}, nil)
		if err != nil {
			t.Fatal(err)
		}
		cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<source_fn_0()<<'\\n';}\n")...)
		checkMapNativeModes(t, cpp, "", fmt.Sprintln(17+23), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testStarModuleExportCompilerMemory)
	}
}

func testStarModuleExportTransport(t *testing.T) {
	for _, first := range []bool{true, false} {
		m := standardTextModule(t, starModuleExportFiles(first), "main.kirsrc", sourcecompiler.Options{})
		checkModuleReexportTransport(t, m)
	}
	emitModuleReexportLibrary(t, starModuleExportFiles(false))
	for i, c := range starModuleExportCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection fixture", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid valid fixture", i, err, diag)
		}
	}
}
