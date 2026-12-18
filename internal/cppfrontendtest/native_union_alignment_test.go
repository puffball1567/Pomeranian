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

func TestCPPFrontendNativeUnionAlignment(t *testing.T) {
	dir := filepath.Join("testdata", "native_union_alignment")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"union alignas(kir_strictest_native_alignment<4ULL, alignof(std::array<",
		"alignas(16ULL) std::int16_t code", "struct alignas(alignof(kir_native_union_"} {
		if !bytes.Contains(cpp, []byte(expected)) {
			t.Fatalf("generated code is missing %q", expected)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable, source.Freestanding = false, true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 2, 2
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "", want)
	for _, limits := range [][2]uint64{{1, 2}, {2, 1}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "layout query type is outside the freestanding core") {
			t.Fatalf("union alignment accepted with caps %v: %v", limits, err)
		}
	}
}

func TestCPPFrontendNativeUnionAlignmentRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	for _, tc := range []struct{ name, program, want string }{
		{"invalid clause", `type U = union alignas(32) alignas(3) { word: uint64 }; function result(): int64 { return sizeOf<U>(); }`, "power of two"},
		{"unsupported provider", `type U = union alignas(alignOf<string>()) { word: uint64 }; function result(): int64 { return sizeOf<U>(); }`, "alignas alignOf requires"},
		{"inactive member", `type U = union alignas(32) { code: uint64; word: uint64 }; function result(): uint64 { let u: U = {code: 2}; u.word = 3; return u.code; }`, "not proven active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(tc.program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected union rejection containing %q: %v", tc.want, err)
			}
		})
	}
	for _, tc := range []struct{ name, declaration string }{
		{"weakened union", `type U = union alignas(1) alignas(4) { word: uint64 }`},
		{"weakened member", `type U = union alignas(32) { word: uint64 alignas(4) }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := opts
			source.SourceFile = filepath.Join(t.TempDir(), "weakened.pome")
			program := tc.declaration + "\nfunction result(): int64 { return alignOf<U>(); }"
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			var log bytes.Buffer
			err := nativebuild.Check(context.Background(), nativebuild.Options{Source: source, Koichiro: source.Koichiro}, &log)
			if err == nil {
				t.Fatal("native check accepted weakened alignment")
			}
			diagnostic := log.String() + err.Error()
			if !strings.Contains(diagnostic, "less than minimum alignment") && !strings.Contains(diagnostic, "alignas cannot weaken") {
				t.Fatalf("expected target alignment rejection: %v\n%s", err, &log)
			}
		})
	}
}
