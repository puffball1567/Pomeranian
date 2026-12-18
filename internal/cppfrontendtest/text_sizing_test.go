package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendTextSizing(t *testing.T) {
	source, err := os.ReadFile("testdata/text_sizing.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	var bindings []outBinding
	for _, binding := range optionalKnownBindings() {
		if binding.Name == "Traceuint64" || binding.Name == "Tracestring" {
			bindings = append(bindings, binding)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{CPPBindings: writeOutCatalog(t, bindings)})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	oracle := "testdata/text_sizing_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 11540 ||
		!strings.HasSuffix(string(want), "0 0 h 1 0 h 1 2 3 4 0 0 h 1 5 6 1 3 h617a7a 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v", err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendTextSizingRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`"x".repeatBytes(1)`, "byte sizing requires"},
		{`"x".repeatBytes(1,2,3)`, "byte sizing requires"},
		{`"x".repeatBytes(false, 2)`, "must be int64"},
		{`"x".repeatBytes(1, uint64(2))`, "must be int64"},
		{`"x".padStartBytes(5, "0")`, "byte sizing requires"},
		{`"x".padEndBytes(5, false, 10)`, "requires byte-string input and padding pattern"},
		{`"x".padStartBytes(uint8(5), "0", 10)`, "must be int64"},
		{`"x".repeatBytes<int64>(1, 2)`, "do not accept explicit type arguments"},
		{`"x".padEndBytes?.(1, "0", 2)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			source := `function result():int64{` + tc.expression + `;return 42;}`
			data, diag, err := invoke(t, buildFrontend(t), source)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid sizing accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}
