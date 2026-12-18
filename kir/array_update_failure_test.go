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

// Emitting observable tags before the trap distinguishes a missing/repeated
// RHS from an ordinary bounds failure. A signal alone cannot prove that order.
func TestArrayUpdateFailureEvaluationOrder(t *testing.T) {
	m := foreignArrayUpdateModule()
	for i := range m.Functions {
		if m.Functions[i].Symbol != "v_evaluate" {
			continue
		}
		for j := range m.Functions[i].Body {
			s := &m.Functions[i].Body[j]
			if s.Op != "if" {
				continue
			}
			index := ownedCall("switch_probe", TypeU32, effectConstant(3), effectConstant(2))
			s.Then[1].Index = &index
		}
	}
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
inline std::uint32_t mark(std::uint32_t tag) noexcept {
  std::printf("%u\n",tag);std::fflush(stdout);return 0;
}
}
`
	if err := os.WriteFile(filepath.Join(dir, "void_calls.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(dir, "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/array_update_failure_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("oracle build: %v %s", err, out)
	}
	var expected [][]byte
	for mode := range arrayUpdateOperators {
		out, diagnostic, err := foreignRun(t, oracle, fmt.Sprint(mode))
		want := "3\n4\n"
		if mode >= 11 {
			want = "3\n"
		}
		if err != nil || string(out) != want {
			t.Fatalf("Go evaluation order %d: %v %s %s", mode, err, out, diagnostic)
		}
		expected = append(expected, out)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := foreignCompile(t, "c++", cpp, opt, "-I"+dir, "-fno-exceptions", "-fno-rtti")
		for mode, want := range expected {
			out, diagnostic, err := foreignRun(t, binary, fmt.Sprint(mode))
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("expected native trap %d: %v %s", mode, err, diagnostic)
			}
			if !nativefailstoptest.Stopped(exit) || !bytes.Equal(out, want) {
				t.Fatalf("native evaluation/trap %d: %v %s %s", mode, err, out, diagnostic)
			}
		}
	}
	t.Log("13 failing indexed updates: Go panic and C++ O0/O2 trap preserve exact index/RHS event order")
}
