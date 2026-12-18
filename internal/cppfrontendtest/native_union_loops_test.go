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

func TestCPPFrontendNativeUnionLoopJoins(t *testing.T) {
	fixture := filepath.Join("testdata", "native_union_loops")
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(fixture, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "42\n" {
		t.Fatalf("unexpected result from C++ loop reference: %q", want)
	}
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	opts.Freestanding, opts.Executable = true, false
	opts.FreestandingMaxRecordFields = 1
	checkFreestandingNativeStructObjects(t, ctx, opts, "source_fn_0", "", want)
}

func TestCPPFrontendNativeUnionLoopJoinRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	for _, tc := range []struct{ name, body, want string }{
		{"for update invalidates guard", `for (; payload.ticks < limit; payload.ready = true) { continue; } return 0;`, "not proven active"},
		{"continue changes member before update", `for (; limit > 0; payload.ticks++) { payload.ready = false; continue; } return 0;`, "not proven active"},
		{"normal backedge changes the guard member", `while (payload.ticks < limit) { payload.ready = true; } return 0;`, "not proven active"},
		{"continue from switch changes the guard member", `while (payload.ticks < limit) { switch (limit) { case 1: payload.ready = true; continue; } break; } return 0;`, "not proven active"},
		{"continue through catch changes the guard member", `while (payload.ticks < limit) { try { throw 1; } catch (code) { payload.ready = true; continue; } } return 0;`, "not proven active"},
		{"copy chain loses a fact after one iteration", `let follower: Payload = { ticks: 2 }; while (follower.ticks < limit) { follower = payload; payload.ready = true; } return 0;`, "no proven active member"},
		{"zero iterations and break disagree", `while (limit > 0) { payload.ready = true; break; } return payload.ticks;`, "not proven active"},
		{"break through try changes a member", `while (true) { try { payload.ready = true; break; } catch (code) { payload.ticks = 3; break; } } return payload.ticks;`, "not proven active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `type Payload = union { ticks: uint64; ready: boolean };
function probe(limit: uint64): uint64 { let payload: Payload = { ticks: 1 }; `
			program := prefix + tc.body + ` } function result(): uint64 { return probe(1); }`
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected active-member rejection containing %q: %v", tc.want, err)
			}
		})
	}
}
