package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedOwnerCapturesShapes(t *testing.T) {
	for i, source := range borrowedOwnerCaptureShapes() {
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

func TestCPPFrontendBorrowedOwnerCapturesRejections(t *testing.T) {
	for i, source := range borrowedOwnerCaptureBadSources() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid borrowed callable accepted", i, err)
		}
		if !strings.Contains(err.Error(), "KIR") && !strings.Contains(err.Error(), "frontend") {
			t.Fatal("unrelated rejection", i, err)
		}
	}
}

func TestCPPFrontendBorrowedOwnerCapturesResources(t *testing.T) {
	for i, source := range []string{borrowedOwnerCaptureBounded, borrowedOwnerCaptureNative} {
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

func TestCPPFrontendBorrowedOwnerCapturesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, s := range append([]string{borrowedOwnerCaptureSource(), borrowedOwnerCaptureScalar, borrowedOwnerCaptureBounded, borrowedOwnerCaptureNative}, borrowedOwnerCaptureShapes()...) {
		add(s, false)
	}
	for i, s := range borrowedOwnerCaptureBadSources() {
		add(s, i >= 4)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d borrowed owning-callable compiler graphs", len(cases))
}
