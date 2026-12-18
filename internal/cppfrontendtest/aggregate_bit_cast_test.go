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

func TestCPPFrontendAggregateBitCast(t *testing.T) {
	dir := filepath.Join("testdata", "aggregate_bit_cast")
	frontend, checker := buildFrontend(t), os.Getenv("KIR_KOICHIRO")
	for _, tc := range []struct {
		name, source, reference string
		freestanding            bool
	}{
		{"integer arrays", "main.pome", "reference.cpp", true},
		{"native struct arrays", "struct_arrays.pome", "struct_arrays.cpp", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			source := sourcecompiler.Options{Frontend: frontend, Koichiro: checker, Emit: "cpp", Executable: true,
				SourceFile: filepath.Join(dir, tc.source)}
			cpp, err := sourcecompiler.Generate(ctx, source, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(cpp, []byte("padding-free target layout")) || !bytes.Contains(cpp, []byte("std::bit_cast<")) {
				t.Fatal("generated C++ is missing its layout guard or native cast")
			}
			want := nativeReferenceResult(t, ctx, filepath.Join(dir, tc.reference))
			checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
			if tc.freestanding {
				source.Executable, source.Freestanding = false, true
				source.FreestandingMaxArrayElements = 48
				checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "", want)
				source.FreestandingMaxArrayElements--
				out, err := sourcecompiler.Generate(ctx, source, nil)
				if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "outside the freestanding core") {
					t.Fatalf("byte array exceeded freestanding limit: %v", err)
				}
			}
		})
	}
}

func TestCPPFrontendAggregateBitCastRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	for _, tc := range []struct{ name, expr, want string }{
		{"mismatched widths", `bitCast<uint32[3]>([uint16(1), uint16(2)])`, "equal payload byte counts"},
		{"zero extent", `bitCast<uint64[0]>(uint64(1))`, "nonempty arrays"},
		{"boolean array", `bitCast<uint8>([true])`, "fixed-width integer members"},
		{"floating array", `bitCast<float32[1]>(uint32(1))`, "fixed-width integer members"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := "function result(): int64 { const value = " + tc.expr + "; return 0; }"
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected bitCast rejection containing %q: %v", tc.want, err)
			}
		})
	}
	const padded = `type Element = struct { tag: uint8; value: uint16 }
function result(): int64 {
  const pair: Element[2] = [{tag: 1, value: 2}, {tag: 3, value: 4}]
  return bitCast<uint8[6]>(pair).length
}`
	opts.SourceFile = filepath.Join(t.TempDir(), "padded.pome")
	if err := os.WriteFile(opts.SourceFile, []byte(padded), 0600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	err := nativebuild.Check(context.Background(), nativebuild.Options{Source: opts, Koichiro: opts.Koichiro}, &log)
	if err == nil || !strings.Contains(log.String()+err.Error(), "padding-free target layout") {
		t.Fatalf("expected target layout rejection: %v\n%s", err, &log)
	}
}
