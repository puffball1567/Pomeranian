package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendImportedModuleTypes(t *testing.T) {
	if !t.Run("Transport", testImportedModuleTypeTransport) || !t.Run("Rejections", testImportedModuleTypeRejections) {
		return
	}
	ok := t.Run("Matrix", func(t *testing.T) { checkModuleReexportMatrix(t, importedModuleTypeFiles()) })
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, importedModuleTypeFiles())
		for _, name := range []string{"FrozenBytes", "CounterAlias", "SourceMessage"} {
			if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
				t.Fatal("source type alias leaked as native public identity", name)
			}
		}
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		checkMapNativeModes(t, importedModuleTypeFreestandingCPP(t), "", fmt.Sprintln(17+23), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testImportedModuleTypeCompilerMemory)
	}
}

func testImportedModuleTypeTransport(t *testing.T) {
	m := standardTextModule(t, importedModuleTypeFiles(), "main.kirsrc", sourcecompiler.Options{})
	checkModuleReexportTransport(t, m)
	emitModuleReexportLibrary(t, importedModuleTypeFiles())
	importedModuleTypeFreestandingCPP(t)
	for i, c := range importedModuleTypeCompilerInputs(t) {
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
