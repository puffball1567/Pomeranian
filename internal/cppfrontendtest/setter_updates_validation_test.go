package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func TestCPPFrontendSetterUpdateShapes(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	for i, s := range setterUpdateShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendSetterUpdateRejections(t *testing.T) {
	for i, s := range setterUpdateBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), s)
		if err == nil || len(data) != 0 || diag == "" {
			t.Fatal("missing frontend update rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid update accepted", i, err)
		}
	}
}
func TestCPPFrontendSetterUpdateCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(setterUpdateSource(), false)
	for _, s := range setterUpdateShapes() {
		add(s, false)
	}
	for _, s := range setterUpdateBadSources() {
		add(s, true)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeEnumCatalog(t)))
	t.Logf("%d setter-update compiler graphs", len(cases))
}
