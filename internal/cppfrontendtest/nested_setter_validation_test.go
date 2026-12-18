package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNestedSetterShapes(t *testing.T) {
	slots := uint32(1)
	catalog := nativeEnumCatalog(t)
	for i, s := range nestedSetterShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog, BoxSlots: &slots})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendNestedSetterRejections(t *testing.T) {
	for i, c := range nestedSetterBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.frontendReject {
			if err == nil || len(data) != 0 || diag == "" {
				t.Fatal("missing frontend rejection", i, err, diag)
			}
		} else if err != nil || diag != "" {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid nested setter accepted", i, err)
		}
	}
}
func TestCPPFrontendNestedSetterCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(nestedSetterSource(), false)
	add(nestedSetterScalarSource, false)
	for _, s := range nestedSetterShapes() {
		add(s, false)
	}
	for _, c := range nestedSetterBadSources() {
		add(c.source, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeEnumCatalog(t)))
	t.Logf("%d nested-setter compiler graphs", len(cases))
}
