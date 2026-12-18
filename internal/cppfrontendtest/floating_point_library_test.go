package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendFloatingPointLibrary(t *testing.T) {
	source := floatingPointDeclarations + `
export function Calc(a:float64,b:float64):float64{return Arithmetic64(a,b);}
export c function narrow(a:float64):float32{return Narrow(a);}
export c function widen(a:float32):float64{return Widen(a);}`
	data, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const client = `#include "library.hpp"
#include <bit>
#include <cmath>
#include <iostream>
extern "C" double c_probe(double);
static std::uint64_t Bits(double v){return std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v);}
int main(){std::uint64_t u,v;while(std::cin>>u>>v){const double a=std::bit_cast<double>(u),b=std::bit_cast<double>(v);std::cout<<Bits(sample::Calc(a,b))<<' '<<Bits(c_probe(a))<<'\n';}}`
	const cclient = `#include "cabi.h"
double c_probe(double value){return widen(narrow(value));}`
	for name, value := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(client), "cabi.h": cabi, "probe.c": []byte(cclient)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	cases := floatingInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.a, c.b)
		a, b := math.Float64frombits(c.a), math.Float64frombits(c.b)
		sum, diff := float64(a+b), float64(a-b)
		product := float64(sum * diff)
		fmt.Fprintln(&want, float64Bits(float64(product/b)), float64Bits(float64(float32(a))))
	}
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			common := []string{"-fno-pie", "-gdwarf-4"}
			switch mode {
			case "O0", "O2":
				common = append(common, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				common = append(common, "-O1", "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				common = append(common, "-O1", "-fsanitize=leak")
			default:
				common = append(common, "-O1")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			for _, unit := range []struct{ compiler, standard, file string }{{"clang++", "-std=c++20", "library.cpp"}, {"clang++", "-std=c++20", "client.cpp"}, {"clang", "-std=c11", "probe.c"}} {
				args := append([]string{unit.standard}, common...)
				args = append(args, "-c", filepath.Join(dir, unit.file), "-o", filepath.Join(dir, unit.file+".o"))
				if out, err := exec.CommandContext(ctx, unit.compiler, args...).CombinedOutput(); err != nil {
					t.Fatalf("compile %s: %v %s", unit.file, err, out)
				}
			}
			binary := filepath.Join(dir, mode)
			args := append([]string{}, common...)
			args = append(args, "-no-pie", filepath.Join(dir, "library.cpp.o"), filepath.Join(dir, "client.cpp.o"), filepath.Join(dir, "probe.c.o"), "-o", binary)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("link: %v %s", err, out)
			}
			cmd := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			cmd.Stdin = strings.NewReader(input.String())
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != want.String() {
				t.Fatalf("native C/C++ ABI comparison: %v got %d bytes want %d", err, len(out), want.Len())
			}
		})
	}
	t.Logf("%d inputs x two results x five modes = %d exact/classified results; separately compiled C++ library and C11 caller", len(cases), len(cases)*10)
}

func TestCPPFrontendFloatingPointRejectsFastMath(t *testing.T) {
	data, diag, err := invoke(t, buildFrontend(t), `function result():float64{return 1.25;}`)
	if err != nil {
		t.Fatalf("frontend %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "fast.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"-ffast-math", "-ffinite-math-only"} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", flag, "-c", path, "-o", filepath.Join(dir, "fast.o")).CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(out), "KIR floating-point semantics do not permit") {
			t.Fatalf("unsafe FP flags must be rejected: %v %s", err, out)
		}
	}
}
