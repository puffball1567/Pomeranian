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

func TestNestedArrayFailureEvaluationOrder(t *testing.T) {
	m := foreignSwitchModule()
	for fi := range m.Functions {
		f := &m.Functions[fi]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = nil
		mode := uint32(0)
		for _, rank := range []int{2, 3} {
			typ := TypeU32
			for i := 0; i < rank; i++ {
				typ = ArrayType(2, typ)
			}
			for depth := 0; depth < rank; depth++ {
				indices := make([]Expression, rank)
				for i := range indices {
					value := uint32(0)
					if i == depth {
						value = 2
					}
					indices[i] = ownedCall("switch_probe", TypeU32, effectConstant(uint32(i+1)), effectConstant(value))
				}
				for _, op := range []string{"read", "array-set", "array-update"} {
					rhs := ownedCall("switch_probe", TypeU32, effectConstant(4), effectConstant(7))
					body := []Statement{{Op: "declare", Name: "a", Type: typ}}
					if op == "read" {
						body = append(body, voidDiscard(nestedArrayRead(ownedVar("a", typ), indices...)))
					} else {
						s := Statement{Op: op, Name: "a", Type: typ, Indices: indices, Value: &rhs}
						if op == "array-update" {
							s.Operator = "+"
						}
						body = append(body, s)
					}
					cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(mode))
					f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
					mode++
				}
			}
		}
		f.Body = append(f.Body, ownedReturn(effectConstant(0)))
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
inline std::uint32_t mark(std::uint32_t tag) noexcept {std::printf("%u\n",tag);std::fflush(stdout);return 0;}
}
`
	if err := os.WriteFile(filepath.Join(dir, "void_calls.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(dir, "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/nested_arrays_failure_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	var expected [][]byte
	for mode := 0; mode < 15; mode++ {
		want := "1\n2\n"
		if mode >= 6 {
			want += "3\n"
		}
		if mode%3 != 0 {
			want += "4\n"
		}
		out, diag, err := foreignRun(t, oracle, fmt.Sprint(mode))
		if err != nil || string(out) != want {
			t.Fatalf("Go order %d: %v %s %s", mode, err, out, diag)
		}
		expected = append(expected, out)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := foreignCompile(t, "c++", cpp, opt, "-I"+dir, "-fno-exceptions", "-fno-rtti")
		for mode, want := range expected {
			out, diag, err := foreignRun(t, binary, fmt.Sprint(mode))
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("missing trap %d: %v %s", mode, err, diag)
			}
			if !nativefailstoptest.Stopped(exit) || !bytes.Equal(out, want) {
				t.Fatalf("native order/trap %d: %v %s %s", mode, err, out, diag)
			}
		}
	}
	t.Log("15 nested reads/stores/updates: all index calls and RHS calls precede bounds traps at every 2D/3D dimension; native Go and C++ O0/O2 agree")
}
