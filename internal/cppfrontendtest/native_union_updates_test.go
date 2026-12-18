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

func TestCPPFrontendNativeUnionUpdates(t *testing.T) {
	for _, tc := range []struct{ fixture, result string }{
		{"native_union_updates", "1296\n"},
		{"native_union_update_effects", "start\ndelta\nbool\n33\n"},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			fixture := filepath.Join("testdata", tc.fixture)
			opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
				Emit: "cpp", Executable: true, SourceFile: filepath.Join(fixture, "main.pome")}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			cpp, err := sourcecompiler.Generate(ctx, opts, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
			if want != tc.result {
				t.Fatalf("unexpected result from C++ update reference: %q", want)
			}
			checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
			if tc.fixture == "native_union_updates" {
				opts.Freestanding, opts.Executable = true, false
				opts.FreestandingMaxRecordFields = 1
				checkFreestandingNativeStructObjects(t, ctx, opts, "source_fn_0", "", want)
			}
		})
	}
}

func TestCPPFrontendNativeUnionUpdateRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	for _, tc := range []struct{ name, body, want string }{
		{"uninitialized compound assignment", `let p: Payload; p.count += 4;`, "not proven active"},
		{"inactive member increment", `let p: Payload = { ready: true }; p.count++;`, "not proven active"},
		{"inactive member logical assignment", `let p: Payload = { count: 1 }; p.ready &&= false;`, "not proven active"},
		{"const receiver", `const p: Payload = { count: 1 }; --p.count;`, "must be initialized and mutable"},
		{"numeric update on boolean", `let p: Payload = { ready: false }; p.ready |= true;`, "compound update requires"},
		{"remainder on float", `let p: Payload = { number: 1.0 }; p.number %= 2.0;`, "compound update requires"},
		{"mixed integer widths", `let p: Payload = { count: 1 }; p.count += int16(3);`, "field update type mismatch"},
		{"negative shift", `let p: Payload = { count: 1 }; p.count <<= -1;`, "negative constant shift count"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `type Payload = union { count: uint64; ready: boolean; number: float64 };
function result(): uint64 { `
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(prefix+tc.body+`return 0; }`))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected update rejection containing %q: %v", tc.want, err)
			}
		})
	}
}
