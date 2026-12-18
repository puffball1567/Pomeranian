package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeUnionFloating(t *testing.T) {
	dir := filepath.Join("testdata", "native_union_floating")
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "313261\n" {
		t.Fatalf("reference did not observe all expected floating values and layout: %q", want)
	}
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}

func TestCPPFrontendNativeUnionFloatingProfile(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	const source = `type Payload = union { code: uint64; sample: float64 }
function result(): uint64 { let payload: Payload = { code: 9 }; return payload.code; }`
	cpp, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(source))
	if err != nil || !strings.Contains(string(cpp), "KIR requires IEEE binary32/binary64") {
		t.Fatalf("a declared float member must select the floating-point profile: %v", err)
	}
	opts.Freestanding = true
	opts.FreestandingMaxRecordFields = 1
	for _, program := range []string{
		source,
		`type Payload = union { code: uint64; sample: float64 }
function result(): uint64 { return uint64(sizeOf<Payload>()); }`,
		`type Payload = union { sample: float32 }
type Aligned = struct alignas(alignOf<Payload>()) { code: uint64 }
function result(): uint64 { return uint64(sizeOf<Aligned>()); }`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "freestanding core") {
			t.Fatalf("floating union accepted by integer-only freestanding profile: %v", err)
		}
	}
}
