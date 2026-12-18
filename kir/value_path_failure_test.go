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

func TestValuePathFailureEvaluationOrder(t *testing.T) {
	m := foreignSwitchModule()
	typ := mixedPathType()
	probe := func(tag, value uint32) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), effectConstant(value))
	}
	m.Functions = append(m.Functions, Function{Name: "Make", Symbol: "path_make", Result: typ, Body: []Statement{{Op: "declare", Name: "data", Type: typ}, voidDiscard(probe(4, 0)), ownedReturn(ownedVar("data", typ))}})
	for fi := range m.Functions {
		f := &m.Functions[fi]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = nil
		for mode := 0; mode < 32; mode++ {
			depth, op := mode/15, mode%15
			if mode >= 30 {
				depth, op = mode-30, 0
			}
			indices := []Expression{probe(1, 0), probe(2, 0)}
			indices[depth] = probe(uint32(depth+1), 2)
			path := mixedPath(indices[0], indices[1])
			base := ownedVar("data", typ)
			body := []Statement{{Op: "declare", Name: "data", Type: typ}}
			if mode >= 30 {
				base = ownedCall("path_make", typ)
				body = nil
			}
			if op == 0 {
				body = append(body, voidDiscard(pathRead(base, path)))
			} else {
				rhs := probe(3, 3)
				s := Statement{Op: "value-set", Name: "data", Type: typ, Path: path, Value: &rhs}
				if op >= 2 {
					s.Op = "value-update"
					s.Operator = arrayUpdateOperators[op-2]
					if op >= 13 {
						s.Operator = []string{"+", "-"}[op-13]
						rhs = effectConstant(1)
					}
				}
				body = append(body, s)
			}
			condition := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &condition, Then: body})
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
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/value_path_failure_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	var expected [][]byte
	for mode := 0; mode < 32; mode++ {
		want := "1\n2\n"
		if mode < 30 && mode%15 > 0 && mode%15 < 13 {
			want += "3\n"
		}
		if mode >= 30 {
			want = "4\n" + want
		}
		out, diag, err := foreignRun(t, oracle, fmt.Sprint(mode))
		if err != nil || string(out) != want {
			t.Fatalf("Go trace %d: %v %s %s", mode, err, out, diag)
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
				t.Fatalf("native trace/trap %d: %v %s %s", mode, err, out, diag)
			}
		}
	}
	t.Log("32 mixed-path failure cases: native Go and C++ O0/O2 agree on every pre-trap base/index/RHS event")
}
