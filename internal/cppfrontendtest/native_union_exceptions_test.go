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

func TestCPPFrontendNativeUnionExceptionJoins(t *testing.T) {
	fixture := filepath.Join("testdata", "native_union_exceptions")
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(fixture, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "357\n" {
		t.Fatalf("unexpected result from C++ exception reference: %q", want)
	}
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}

func TestCPPFrontendNativeUnionExceptionJoinRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp"}
	for _, tc := range []struct{ name, body, want string }{
		{"throws on either side of a write", `try { if (flag) { throw 1; } payload.ticks = 8; throw 2; } catch (code) { return payload.ticks; }`, "not proven active"},
		{"throwing helper before activation", `try { raiseIf(flag); payload.ticks = 8; } catch (code) { const saved = payload; return saved.ticks; } return payload.ticks;`, "not proven active"},
		{"normal and exceptional continuations disagree", `try { payload.ticks = 8; raiseIf(flag); } catch (code) { payload.ready = true; } return payload.ticks;`, "not proven active"},
		{"loop backedge may reach a throw with a different member", `try { payload.ticks = 8; let i: uint64 = 0; while (i < 2) { if (i === 1) { throw 1; } payload.ready = true; i += 1; } payload.ticks = 9; } catch (code) { if (flag) { return payload.ticks; } } return 0;`, "not proven active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `type Payload = union { ticks: uint64; ready: boolean };
function raiseIf(flag: boolean): void { if (flag) { throw 1; } }
function probe(flag: boolean): uint64 { let payload: Payload = { ready: true }; `
			program := prefix + tc.body + ` } function result(): uint64 { return probe(false); }`
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected active-member rejection containing %q: %v", tc.want, err)
			}
		})
	}
}
