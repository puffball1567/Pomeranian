package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func TestCPPFrontendOwnedSetterShapes(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	for i, s := range ownedSetterShapes() {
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
func TestCPPFrontendOwnedSetterRejections(t *testing.T) {
	for i, c := range ownedSetterBadSources() {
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
			t.Fatal("invalid owned setter accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedSetterCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(ownedSetterSource(), false)
	add(ownedSetterScalarSource, false)
	for _, s := range ownedSetterShapes() {
		add(s, false)
	}
	for _, c := range ownedSetterBadSources() {
		add(c.source, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeEnumCatalog(t)))
	t.Logf("%d owned-setter compiler graphs", len(cases))
}
