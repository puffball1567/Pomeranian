package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendMethodOverloadInferenceShapes(t *testing.T) {
	for i, s := range methodOverloadInferenceShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendMethodOverloadInferenceRejections(t *testing.T) {
	for i, s := range methodOverloadInferenceBadPrograms() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid overloaded callback accepted", i, err)
		}
		if i == 0 || i == 1 || i == 2 || i == 5 || i == 11 {
			if !strings.Contains(err.Error(), "ambiguous inferred array method overload") {
				t.Fatal("overload tie was not rejected as ambiguous", i, err)
			}
		}
	}
}
func TestCPPFrontendMethodOverloadInferenceAllocations(t *testing.T) {
	checkBorrowedInferenceAllocations(t, methodOverloadInferenceScalar())
}

func TestCPPFrontendMethodOverloadInferenceLegacyInputs(t *testing.T) {
	t.Run("instance", testInstanceGenericInputs)
	t.Run("extension", testGenericExtensionInputs)
}
func TestCPPFrontendMethodOverloadInferenceCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	for _, s := range append(append([]string{methodOverloadInferenceSource(), methodOverloadInferenceScalar()}, methodOverloadInferenceShapes()...), methodOverloadInferenceBadPrograms()...) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		p := filepath.Join(d, "main.kirsrc")
		_, _, err := invoke(t, buildFrontend(t), "", "--source-file", p)
		cases = append(cases, standardTextCompilerInput{p, err != nil})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d valid/invalid compiler graphs; invalid programs never execute", len(cases))
}
