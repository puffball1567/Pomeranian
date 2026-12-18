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

func TestCPPFrontendArrayRangeEdit(t *testing.T) {
	source, err := os.ReadFile("testdata/array_range_edit.kirsrc")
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
	oracle := "testdata/array_range_edit_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 31963 || !strings.HasSuffix(string(want), "1 2 3 4 8 1 5 6 7 42 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v", err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendArrayRangeEditRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`xs.toFilled()`, "toFilled requires"},
		{`xs.toFilled(0, 0, 1, 2)`, "toFilled requires"},
		{`xs.toFilled("invalid")`, "toFilled value must match"},
		{`xs.toFilled(256)`, "literal"},
		{`xs.toFilled(0, uint64(1))`, "positions must be int64"},
		{`xs.toCopiedWithin(0)`, "toCopiedWithin requires"},
		{`xs.toCopiedWithin(0, 1, false)`, "positions must be int64"},
		{`toCopiedWithin("bytes", 0, 1)`, "copyable fixed or owning array elements"},
		{`xs.toFilled<uint8>(0)`, "do not accept explicit type arguments"},
		{`xs.toCopiedWithin?.(0, 0)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			source := `function result():int64{const xs:Array<uint8>=[42];` + tc.expression + `;return 42;}`
			data, diag, err := invoke(t, buildFrontend(t), source)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid range edit accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}

func TestCPPFrontendArrayRangeEditFreestanding(t *testing.T) {
	source := `function result():int64{const xs:[3]int64=[8,14,20];return xs.toFilled(42,-1).toCopiedWithin(0,-1).atOr(0,0);}`
	options := sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 3}
	data, err := generateCPPImport(t, source, options)
	if err != nil || len(data) == 0 {
		t.Fatalf("freestanding fixed array edit failed: %v", err)
	}
	options.FreestandingMaxArrayElements = 2
	data, err = generateCPPImport(t, source, options)
	if err == nil || len(data) != 0 {
		t.Fatal("fixed array edit bypassed the array budget")
	}
}
