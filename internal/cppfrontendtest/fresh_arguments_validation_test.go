package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func TestCPPFrontendFreshArgumentsShapes(t *testing.T) {
	options := freshArgumentsOptions(t)
	for i, s := range freshArgumentsShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", options)
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendFreshArgumentsRejections(t *testing.T) {
	for i, c := range freshArgumentsBadSources() {
		_, diag, err := invoke(t, buildFrontend(t), c)
		if err != nil || diag != "" {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, c, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owner snapshot call accepted", i, err)
		}
	}
}
func TestCPPFrontendFreshArgumentsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, s := range freshArgumentsInputs(t) {
		add(s, false)
	}
	for _, c := range freshArgumentsBadSources() {
		add(c, false)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d fresh-argument compiler graphs", len(cases))
}

func TestCPPFrontendFreshArgumentsResources(t *testing.T) {
	options := freshArgumentsOptions(t)
	for i, source := range []string{freshArgumentsBoundedSource, freshArgumentsNativeSource} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", options)
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
