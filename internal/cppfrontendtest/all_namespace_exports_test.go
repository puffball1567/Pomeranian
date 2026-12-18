package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNamespaceExports(t *testing.T) {
	if !t.Run("Transport", testNamespaceExportTransport) {
		return
	}
	ok := t.Run("Matrix", func(t *testing.T) {
		checkModuleReexportMatrix(t, namespaceExportFiles(),
			moduleExportObservation{"ComponentText", func(uint64) any { return exportConstantText + "!" }},
			moduleExportObservation{"ComponentCode", func(seed uint64) any { return int64(int16(seed) + int16(1)) }},
			moduleExportObservation{"NamespaceHygiene", func(uint64) any { return int64(77 + 95) }},
			moduleExportObservation{"NamespaceConversion", func(uint64) any { return uint64(7) }})
	})
	ok = t.Run("Generics", func(t *testing.T) {
		checkGenericDefaultsMatrix(t, standardTextModule(t, namespaceExportMixedFiles(true), "main.kirsrc", sourcecompiler.Options{}))
	}) && ok
	ok = t.Run("Overloads", func(t *testing.T) { checkModuleOverloadFilesMatrix(t, namespaceExportMixedFiles(false)) }) && ok
	ok = t.Run("Library", func(t *testing.T) {
		artifact, cabi := emitModuleReexportLibrary(t, namespaceExportFiles())
		checkModuleReexportLibrary(t, artifact, cabi)
	}) && ok
	ok = t.Run("Freestanding", func(t *testing.T) {
		checkMapNativeModes(t, emitModuleReexportFreestanding(t, namespaceExportFreestandingFiles()), "", fmt.Sprintln(40), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	}) && ok
	if ok {
		t.Run("CompilerMemory", testNamespaceExportCompilerMemory)
	}
}

func testNamespaceExportTransport(t *testing.T) {
	m := standardTextModule(t, namespaceExportFiles(), "main.kirsrc", sourcecompiler.Options{})
	checkModuleReexportTransport(t, m)
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "$namespace_module_") {
		t.Fatal("compiler namespace identity escaped into KIR")
	}
	emitModuleReexportLibrary(t, namespaceExportFiles())
	emitModuleReexportFreestanding(t, namespaceExportFreestandingFiles())
	testNamespaceExportRejections(t)
}
