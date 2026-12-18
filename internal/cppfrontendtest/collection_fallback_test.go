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

func TestCPPFrontendCollectionFallback(t *testing.T) {
	source, err := os.ReadFile("testdata/collection_fallback.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	var bindings []outBinding
	for _, binding := range optionalKnownBindings() {
		if binding.Name == "Traceuint64" {
			bindings = append(bindings, binding)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{CPPBindings: writeOutCatalog(t, bindings)})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	oracle := "testdata/collection_fallback_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 7200 || !strings.HasSuffix(string(want), "4 5 3 0 4 5 3 17 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v", err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendCollectionFallbackRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`xs.atOr(0)`, "sequence fallback access requires"},
		{`xs.readOr(false, 0)`, "sequence index must be"},
		{`xs.atOr(0, "invalid")`, "sequence fallback must match"},
		{`"A".atOr(0, 256)`, "literal"},
		{`xs.atOr<int64>(0, 9)`, "do not accept explicit type arguments"},
		{`table.getOr(0, 1)`, "Map key type mismatch"},
		{`table.getOr("key", false)`, "Map value type mismatch"},
		{`mapGetOr<int64>(table, "key", 42)`, "does not accept explicit type arguments"},
		{`table.getOr?.("key", 0)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			source := `function result():int64{const xs:Array<int64>=[42];const table=new Map<string,int64>();` + tc.expression + `;return 42;}`
			data, diag, err := invoke(t, buildFrontend(t), source)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid call accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}
