package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeStructMultipleAlignments(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_multiple_alignments")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"alignas(kir_strictest_native_alignment<4ULL, alignof(std::array<",
		"alignas(kir_strictest_native_alignment<1ULL, alignof(std::uint64_t), 2ULL>())",
		"unsupported native alignment request"} {
		if !bytes.Contains(cpp, []byte(expected)) {
			t.Fatalf("missing combined alignment %q", expected)
		}
	}
	if bytes.Contains(cpp, []byte("alignas(0ULL)")) {
		t.Fatal("zero requests should keep the natural alignment")
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable, source.Freestanding = false, true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 3, 4
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "referenceMultipleAlignments", want)
	source.FreestandingMaxArrayElements = 2
	out, err := sourcecompiler.Generate(ctx, source, nil)
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "outside the freestanding core") {
		t.Fatalf("array alignment provider escaped the freestanding cap: %v", err)
	}
}

func TestCPPFrontendNativeStructMultipleAlignmentRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	for _, tc := range []struct{ name, declaration, want string }{
		{"invalid numeric", `type T = struct alignas(32) alignas(3) { tag: uint8 }`, "power of two"},
		{"invalid type", `type T = struct alignas(32) alignas(alignOf<string>()) { tag: uint8 }`, "alignas alignOf requires"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := tc.declaration + "\nfunction result(): int64 { return alignOf<T>(); }"
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected alignment rejection containing %q: %v", tc.want, err)
			}
		})
	}
	for _, tc := range []struct{ name, declaration string }{
		{"weakened struct", `type T = struct alignas(1) alignas(alignOf<uint16>()) { count: uint64 }`},
		{"weakened member", `type T = struct { count: uint64 alignas(1) alignas(alignOf<uint16>()) }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := opts
			source.SourceFile = filepath.Join(t.TempDir(), "weakened.pome")
			program := tc.declaration + "\nfunction result(): int64 { return alignOf<T>(); }"
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			var log bytes.Buffer
			err := nativebuild.Check(context.Background(), nativebuild.Options{Source: source, Koichiro: source.Koichiro}, &log)
			if err == nil {
				t.Fatal("native check accepted stronger natural alignment than all requested alignments")
			}
			diagnostic := log.String() + err.Error()
			if !strings.Contains(diagnostic, "less than minimum alignment") && !strings.Contains(diagnostic, "alignas cannot weaken") {
				t.Fatalf("expected target alignment rejection: %v\n%s", err, &log)
			}
		})
	}
}
