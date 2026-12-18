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

func TestCPPFrontendNativeStructTypeAlignment(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_type_alignment")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"alignas(alignof(std::array<", "alignas(alignof(std::uint64_t))"} {
		if !bytes.Contains(cpp, []byte(expected)) {
			t.Fatalf("generated code is missing %q", expected)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable, source.Freestanding = false, true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 4, 4
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "referenceTypeAlignment", want)
	for _, limits := range [][2]uint64{{3, 4}, {4, 3}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "outside the freestanding core") {
			t.Fatalf("alignment provider accepted with caps %v: %v", limits, err)
		}
	}
}

func TestCPPFrontendNativeStructTypeAlignmentRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	for _, tc := range []struct{ name, declaration, want string }{
		{"string", `type T = struct alignas(alignOf<string>()) { tag: uint8 }`, "alignas alignOf requires"},
		{"empty array", `type T = struct alignas(alignOf<uint8[0]>()) { tag: uint8 }`, "nonempty fixed array"},
		{"managed record", `type Key = { tag: uint64 }; type T = struct alignas(alignOf<Key>()) { tag: uint8 }`, "alignas alignOf requires"},
		{"alias cycle", `type T = struct alignas(alignOf<A>()) { tag: uint8 }; type A = T`, "cyclic module type/value dependency"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := tc.declaration + "\nfunction result(): int64 { return alignOf<T>(); }"
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected alignment rejection containing %q: %v", tc.want, err)
			}
		})
	}
	for _, declaration := range []string{
		`type T = struct alignas(alignOf<uint8>()) { count: uint64 }`,
		`type T = struct { count: uint64 alignas(alignOf<uint8>()) }`,
	} {
		opts.SourceFile = filepath.Join(t.TempDir(), "weakened.pome")
		if err := os.WriteFile(opts.SourceFile, []byte(declaration+"\nfunction result(): int64 { return alignOf<T>(); }"), 0600); err != nil {
			t.Fatal(err)
		}
		var log bytes.Buffer
		err := nativebuild.Check(context.Background(), nativebuild.Options{Source: opts, Koichiro: opts.Koichiro}, &log)
		if err == nil {
			t.Fatal("target check accepted a weakened alignment")
		}
		diagnostic := log.String() + err.Error()
		if !strings.Contains(diagnostic, "less than minimum alignment") && !strings.Contains(diagnostic, "alignas cannot weaken") {
			t.Fatalf("expected target alignment rejection: %v\n%s", err, &log)
		}
	}
}
