package kir

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Compare all emitted events before a checked trap with an independent Go
// oracle. This harness uses trusted scalar mark calls, not production logging.
func checkNativeFailureTrace(t *testing.T, m Module, oracleFile string, cases int) {
	t.Helper()
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err = nativefailstoptest.ObserveCPP(cpp)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\nint main(){unsigned mode;if(std::scanf(\"%u\",&mode)!=1)return 90;v_evaluate(7,mode);return 91;}\n")...)
	dir := t.TempDir()
	header := `#pragma once
#include <cstdint>
#include <cstdio>
namespace void_calls {
inline void reset(std::uint32_t) noexcept {}
inline void record(std::uint32_t,std::uint32_t) noexcept {}
inline std::uint32_t peek() noexcept {return 0;}
inline std::uint32_t mark(std::uint32_t tag) noexcept {std::printf("%u\n",tag);std::fflush(stdout);return 0;}
}
`
	if err := os.WriteFile(filepath.Join(dir, "void_calls.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(dir, "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, oracleFile).CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	wants := make([][]byte, cases)
	for mode := range wants {
		out, diag, err := foreignRun(t, oracle, fmt.Sprint(mode))
		if err != nil {
			t.Fatalf("oracle %d: %v %s", mode, err, diag)
		}
		wants[mode] = out
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := foreignCompile(t, "c++", cpp, opt, "-I"+dir, "-fno-exceptions", "-fno-rtti")
		for mode, want := range wants {
			out, diag, err := foreignRun(t, binary, fmt.Sprint(mode))
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("missing trap %d: %v %s", mode, err, diag)
			}
			if !nativefailstoptest.Stopped(exit) || !bytes.Equal(out, want) {
				t.Fatalf("trace/trap %d: %v got %s want %s diagnostic %s", mode, err, out, want, diag)
			}
		}
	}
}
