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

func TestCPPFrontendValueMethodOverloadsLibrary(t *testing.T) {
	source := valueMethodOverloadDeclarations + strings.Replace(valueMethodOverloadEvaluate, "function Evaluate", "export function Evaluate", 1)
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Exports) != 1 || m.Exports[0].Name != "Evaluate" {
		t.Fatal("private receiver overload leaked into exports")
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"Project", "Walk", "Observe", "$method_"} {
		if strings.Contains(string(a.Header), private) {
			t.Fatalf("private method name %s leaked into public header", private)
		}
	}
	dir := t.TempDir()
	for name, body := range map[string][]byte{
		"library.cpp": a.Source,
		"library.hpp": a.Header,
		"client.cpp": []byte(`#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x)std::cout<<sample::Evaluate(x)<<'\n';}`),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, valueMethodOverloadOracle(x))
	}
	for _, opt := range []string{"-O0", "-O2"} {
		t.Run(opt, func(t *testing.T) {
			binary := filepath.Join(dir, "client"+opt)
			object := filepath.Join(dir, "library"+opt+".o")
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			flags := []string{"-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all"}
			args := append(append([]string{}, flags...), "-c", filepath.Join(dir, "library.cpp"), "-o", object)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("library object: %v %s", err, out)
			}
			args = append(append([]string{}, flags...), filepath.Join(dir, "client.cpp"), object, "-o", binary)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("client link: %v %s", err, out)
			}
			cmd := exec.CommandContext(ctx, binary)
			cmd.Stdin = strings.NewReader(input.String())
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != want.String() {
				t.Fatalf("library Go comparison: %v %s", err, out)
			}
		})
	}
	if !t.Failed() {
		t.Log("203 inputs match handwritten Go through a separately compiled C++ library/client at O0/O2 with UBSan")
	}
}
