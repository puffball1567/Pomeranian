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

func TestCPPFrontendNativeUnionRegions(t *testing.T) {
	dir := filepath.Join("testdata", "native_union_regions")
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "1301\n" {
		t.Fatalf("reference did not observe the expected loop and switch paths: %q", want)
	}
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	opts.Freestanding, opts.Executable = true, false
	opts.FreestandingMaxRecordFields = 1
	// Audit the generated object. The reference uses C++ aggregate
	// initialization, which Clang can lower to memset at -O0.
	checkFreestandingNativeStructObjects(t, ctx, opts, "source_fn_0", "", want)
}

func TestCPPFrontendNativeUnionRegionRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	for _, tc := range []struct{ name, region string }{
		{"loop backedge changes condition storage", `while (value.count < 1) { value.ready = true; }`},
		{"loop copy can change active member", `const other: Payload = { ready: true }; while (flag) { value = other; break; }`},
		{"case fallthrough can change active member", `switch (key) { case 1: value.ready = true; case 2: return value.count; }`},
		{"exception after changing active member", `try { value.ready = true; throw 1; } catch (code) { if (flag) { return value.count; } }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `type Payload = union { count: uint64; ready: boolean };
function exercise(flag: boolean, key: uint64): uint64 { let value: Payload = { count: 0 }; `
			program := prefix + tc.region + ` return value.count; } function result(): uint64 { return exercise(true, 1); }`
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "not proven active") {
				t.Fatalf("expected active-member rejection: %v", err)
			}
		})
	}
}
