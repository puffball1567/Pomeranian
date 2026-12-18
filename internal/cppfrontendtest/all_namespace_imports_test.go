package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNamespaceImports(t *testing.T) {
	if !t.Run("Transport", func(t *testing.T) {
		checkModuleReexportTransport(t, standardTextModule(t, namespaceImportFiles(), "main.kirsrc", sourcecompiler.Options{}))
		namespaceImportFreestandingCPP(t)
	}) || !t.Run("Rejections", testNamespaceImportRejections) {
		return
	}
	ok := t.Run("Matrix", func(t *testing.T) {
		checkModuleReexportMatrix(t, namespaceImportFiles(),
			moduleExportObservation{"ComponentText", func(uint64) any { return exportConstantText + "!" }},
			moduleExportObservation{"ComponentCode", func(seed uint64) any { return int64(int16(seed) + int16(1)) }},
			moduleExportObservation{"NamespaceHygiene", func(uint64) any { return int64(77 + 95) }},
			moduleExportObservation{"NamespaceConversion", func(uint64) any { return uint64(3 + 4) }})
	})
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, namespaceImportFiles())
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		checkMapNativeModes(t, namespaceImportFreestandingCPP(t), "", fmt.Sprintln(17+23), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testNamespaceImportCompilerMemory)
	}
}
