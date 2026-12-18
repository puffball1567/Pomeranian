package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendCapturedCallSnapshotsShapes(t *testing.T) {
	for i, source := range capturedCallSnapshotShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendCapturedCallSnapshotsRejections(t *testing.T) {
	for i, s := range capturedCallSnapshotBadSources() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid captured call accepted", i, err)
		}
		if !strings.Contains(err.Error(), "KIR") && !strings.Contains(err.Error(), "frontend") {
			t.Fatal("unrelated rejection", i, err)
		}
	}
}
func TestCPPFrontendCapturedCallSnapshotsResources(t *testing.T) {
	for i, source := range []string{capturedCallSnapshotBounded, capturedCallSnapshotNative} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", freshArgumentsOptions(t))
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendCapturedCallSnapshotsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, s := range append([]string{capturedCallSnapshotSource(), capturedCallSnapshotScalar, capturedCallSnapshotBounded, capturedCallSnapshotNative}, capturedCallSnapshotShapes()...) {
		add(s, false)
	}
	for i, s := range capturedCallSnapshotBadSources() {
		add(s, i >= 4)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d captured-call snapshot compiler graphs", len(cases))
}
