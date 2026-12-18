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

func TestCPPFrontendNativeStructBitCast(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_bit_cast")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", SourceFile: filepath.Join(dir, "main.pome"), Executable: true}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"padding-free target layout", "std::bit_cast<", "std::array<std::uint8_t, 20>"} {
		if !strings.Contains(string(cpp), expected) {
			t.Fatalf("generated C++ is missing %q", expected)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable = false
	source.Freestanding = true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 20, 15
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "", want)
}

func TestCPPFrontendNativeStructBitCastRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	for _, tc := range []struct{ name, declaration, cast, want string }{
		{"size mismatch", `type T = struct {value: uint32}`, `bitCast<T>(uint64(1))`, "equal payload byte counts"},
		{"boolean member", `type T = struct {value: boolean}`, `bitCast<T>(uint8(1))`, "fixed-width integer members"},
		{"float member", `type T = struct {value: float32}`, `bitCast<T>(uint32(1))`, "fixed-width integer members"},
		{"float array operand", `type T = struct {value: uint32}`, `bitCast<T>([float32(1.0)])`, "fixed-width integer members"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.declaration + "\nfunction result(): int64 { const value = " + tc.cast + "; return 0; }"
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(source))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected bitCast rejection containing %q: %v", tc.want, err)
			}
		})
	}
	for _, tc := range []struct{ name, source string }{
		{"member padding", `type T = struct { tag: uint8; value: uint16 }
function result(): int64 { const value: T = {}; return bitCast<uint8[3]>(value).length; }`},
		{"alignment padding", `type T = struct alignas(8) { value: uint32 }
function result(): uint32 { return bitCast<T>(uint32(1)).value; }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := opts
			source.SourceFile = filepath.Join(t.TempDir(), "invalid.pome")
			if err := os.WriteFile(source.SourceFile, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			var log bytes.Buffer
			err := nativebuild.Check(context.Background(), nativebuild.Options{Source: source, Koichiro: source.Koichiro}, &log)
			if err == nil || !strings.Contains(log.String()+err.Error(), "padding-free target layout") {
				t.Fatalf("expected target layout rejection: %v\n%s", err, &log)
			}
		})
	}
}
