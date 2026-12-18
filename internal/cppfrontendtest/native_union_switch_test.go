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

func TestCPPFrontendNativeUnionSwitchJoins(t *testing.T) {
	fixture := filepath.Join("testdata", "native_union_switch")
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(fixture, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "271\n" {
		t.Fatalf("unexpected result from C++ switch reference: %q", want)
	}
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	opts.Freestanding, opts.Executable = true, false
	opts.FreestandingMaxRecordFields = 1
	checkFreestandingNativeStructObjects(t, ctx, opts, "source_fn_0", "", want)
}

func TestCPPFrontendNativeUnionSwitchJoinRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	for _, tc := range []struct{ name, cases string }{
		{"no match remains possible", `case 1: payload.ticks = 1; break;`},
		{"nested break with old active member", `case 1: if (flag) { {break;} } payload.ticks = 1; break; default: payload.ticks = 2;`},
		{"fallthrough disagrees with direct entry", `case 1: payload.ticks = 1; case 2: return payload.ticks; default: payload.ticks = 2;`},
		{"normal default exit with old active member", `case 1: payload.ticks = 1; break; default: payload.valid = true;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `type Payload = union { ticks: uint64; valid: boolean };
function probe(key: uint64, flag: boolean): uint64 {
  let payload: Payload = { valid: false }; switch (key) {`
			program := prefix + tc.cases + `} return payload.ticks; } function result(): uint64 { return probe(1, false); }`
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), `member "ticks" is not proven active`) {
				t.Fatalf("expected active-member rejection: %v", err)
			}
		})
	}
}
