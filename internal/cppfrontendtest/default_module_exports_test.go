package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendDefaultModuleExports(t *testing.T) {
	if !t.Run("Transport", testDefaultModuleExportTransport) || !t.Run("Rejections", testDefaultModuleExportRejections) {
		return
	}
	ok := true
	for _, kind := range []string{"named", "function", "arrow"} {
		ok = t.Run("Matrix"+kind, func(t *testing.T) {
			checkModuleReexportMatrix(t, defaultModuleExportFiles(kind),
				moduleExportObservation{"ComponentText", func(uint64) any { return exportConstantText + "!" }},
				moduleExportObservation{"ComponentCode", func(seed uint64) any { return int64(int16(seed) + int16(1)) }})
		}) && ok
	}
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, defaultModuleExportFiles("function"))
		for _, name := range []string{"DefaultOffset", "_source_default_", "Component"} {
			if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
				t.Fatal("default source declaration leaked as native public API", name)
			}
		}
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		checkMapNativeModes(t, emitModuleReexportFreestanding(t, defaultModuleExportFreestandingFiles()), "", fmt.Sprintln((17+3)*2), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testDefaultModuleExportCompilerMemory)
	}
}

func testDefaultModuleExportTransport(t *testing.T) {
	for _, kind := range []string{"named", "function", "arrow"} {
		m := standardTextModule(t, defaultModuleExportFiles(kind), "main.kirsrc", sourcecompiler.Options{})
		checkModuleReexportTransport(t, m)
	}
	emitModuleReexportLibrary(t, defaultModuleExportFiles("function"))
	emitModuleReexportFreestanding(t, defaultModuleExportFreestandingFiles())
	for i, c := range defaultModuleExportCompilerInputs(t) {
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
