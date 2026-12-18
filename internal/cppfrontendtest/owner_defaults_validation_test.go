package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func TestCPPFrontendOwnerDefaultsShapes(t *testing.T) {
	for i, s := range ownerDefaultsShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendOwnerDefaultsRejections(t *testing.T) {
	for i, c := range ownerDefaultsBadSources() {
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
func TestCPPFrontendOwnerDefaultsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(s string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, s := range ownerDefaultsInputs(t) {
		add(s, false)
	}
	for _, c := range ownerDefaultsBadSources() {
		add(c, false)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d owning-default compiler graphs", len(cases))
}
