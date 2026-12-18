package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendValueMethodsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, valueMethodsSource, valueMethodsOracle)
}

func TestCPPFrontendValueMethodOverloadsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, valueMethodOverloadSource, valueMethodOverloadOracle)
}

func checkValueMethodsNativeMemory(t *testing.T, source string, oracle func(int64) int64) {
	t.Helper()
	data, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	code = append(code, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+symbol+"(x)<<'\\n';}\n")...)
	checkNativeOwnerProgram(t, code)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err := os.WriteFile(path, code, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, oracle(x))
	}
	for _, mode := range []string{"asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			binary := filepath.Join(dir, "program-"+mode)
			flags := []string{"-std=c++20", "-O1", "-fno-pie", "-no-pie", "-gdwarf-4"}
			switch mode {
			case "asan":
				flags = append(flags, "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				flags = append(flags, "-fsanitize=leak")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			args := append(flags, path, "-o", binary)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("build: %v %s", err, out)
			}
			cmd := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			cmd.Stdin = strings.NewReader(input.String())
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != want.String() {
				t.Fatalf("native memory comparison: %v %s", err, out)
			}
		})
	}
	if !t.Failed() {
		t.Log("203 inputs match handwritten Go in the executed native memory modes; see per-mode pass/skip results")
	}
}
