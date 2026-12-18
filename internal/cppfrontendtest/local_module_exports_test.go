package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendLocalModuleExports(t *testing.T) {
	if !t.Run("Transport", testLocalModuleExportTransport) || !t.Run("Rejections", testLocalModuleExportRejections) {
		return
	}
	ok := t.Run("Matrix", func(t *testing.T) { checkModuleReexportMatrix(t, localModuleExportFiles()) })
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, localModuleExportFiles())
		for _, name := range []string{"PrivateAlias", "ConfigWidth", "OtherWidth"} {
			if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
				t.Fatal("local source clause leaked as native public API", name)
			}
		}
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		checkMapNativeModes(t, emitModuleReexportFreestanding(t, localModuleExportFreestandingFiles()), "", fmt.Sprintln((17+3)*2), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testLocalModuleExportCompilerMemory)
	}
}

func testLocalModuleExportTransport(t *testing.T) {
	m := standardTextModule(t, localModuleExportFiles(), "main.kirsrc", sourcecompiler.Options{})
	checkModuleReexportTransport(t, m)
	emitModuleReexportLibrary(t, localModuleExportFiles())
	emitModuleReexportFreestanding(t, localModuleExportFreestandingFiles())
	for i, c := range localModuleExportCompilerInputs(t) {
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
