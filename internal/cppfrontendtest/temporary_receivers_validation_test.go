package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func temporaryReceiversResourceSources() []string {
	bounded := strings.ReplaceAll(freshArgumentsBoundedSource, "p.Borrow(", "(new Host(box(40))).Borrow(")
	bounded = strings.ReplaceAll(bounded, "p.Mutate(", "(new Host(box(40))).Mutate(")
	bounded = strings.ReplaceAll(bounded, "p.Take(", "(new Host(box(40))).Take(")
	native := strings.ReplaceAll(freshArgumentsNativeSource, "p.Borrow(", "(new Host(box(20))).Borrow(")
	native = strings.ReplaceAll(native, "p.Mutate(", "(new Host(box(20))).Mutate(")
	native = strings.ReplaceAll(native, "p.Take(", "(new Host(box(20))).Take(")
	return []string{bounded, native}
}

func TestCPPFrontendTemporaryReceiversShapes(t *testing.T) {
	for i, source := range temporaryReceiversShapes() {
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

func TestCPPFrontendTemporaryReceiversRejections(t *testing.T) {
	for i, source := range temporaryReceiversBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), source)
		if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
			t.Fatal("invalid temporary receiver accepted", i, err)
		}
	}
}

func TestCPPFrontendTemporaryReceiversResources(t *testing.T) {
	for i, source := range temporaryReceiversResourceSources() {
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

func TestCPPFrontendTemporaryReceiversCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, source := range append([]string{temporaryReceiversSource(), temporaryReceiversScalarSource}, temporaryReceiversShapes()...) {
		add(source)
	}
	for _, source := range temporaryReceiversResourceSources() {
		add(source)
	}
	for _, source := range temporaryReceiversBadSources() {
		add(source)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d temporary-receiver compiler graphs", len(cases))
}
