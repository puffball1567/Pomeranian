package cppfrontendtest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

const decisionDriver = `
#include <iostream>
int main() {
  std::int64_t x;
  std::uint64_t bits;
  while (std::cin >> x >> bits) std::cout << DECISION_EVALUATE(x, bits) << '\n';
}
`

func TestCPPFrontendDecisionConditionsDifferential(t *testing.T) {
	checkDecisionConditionMatrix(t, "decision_conditions", "clang++", "g++")
}

func checkDecisionConditionMatrix(t *testing.T, fixture string, referenceCompilers ...string) {
	t.Helper()
	dir, module := loadDecisionFixture(t, fixture)
	checkDecisionModule(t, dir, module, nil, referenceCompilers...)
}

func loadDecisionFixture(t *testing.T, fixture string) (string, kir.Module) {
	t.Helper()
	dir := filepath.Join("testdata", fixture)
	source, err := os.ReadFile(filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatal(err)
	}
	data, diagnostic, err := invoke(t, buildFrontend(t), string(source))
	if err != nil {
		t.Fatalf("frontend: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return dir, module
}

func checkDecisionModule(t *testing.T, dir string, module kir.Module, flags []string, referenceCompilers ...string) {
	t.Helper()
	patterns := []uint64{0, 0x8000000000000000, 0x3ff0000000000000, 0xbff0000000000000,
		1, 0x0000000100000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001,
		0x7f80000000000000, 0xff80000000000000, 0x7fc0000000000000}
	checkDecisionPatterns(t, dir, module, flags, patterns, referenceCompilers...)
}

func checkDecisionPatterns(t *testing.T, dir string, module kir.Module, flags []string, patterns []uint64, referenceCompilers ...string) {
	t.Helper()
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var target string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			target = fn.Symbol
			break
		}
	}
	if target == "" {
		t.Fatal("Evaluate missing")
	}

	var input strings.Builder
	for x := -32; x < 32; x++ {
		for _, bits := range patterns {
			fmt.Fprintln(&input, x, bits)
		}
	}
	reference, err := os.ReadFile(filepath.Join(dir, "reference.cpp"))
	if err != nil {
		t.Fatal(err)
	}
	referencePath := filepath.Join(t.TempDir(), "reference.cpp")
	reference = append(reference, strings.ReplaceAll(decisionDriver, "DECISION_EVALUATE", "evaluate")...)
	if err := os.WriteFile(referencePath, reference, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, flags, referencePath)
	var want string
	for _, compiler := range referenceCompilers {
		binary := filepath.Join(t.TempDir(), "reference")
		args := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", referencePath, "-o", binary}
		if out, err := exec.Command(compiler, append(args, flags...)...).CombinedOutput(); err != nil {
			t.Fatalf("%s reference build: %v\n%s", compiler, err, out)
		}
		cmd := exec.Command(binary)
		cmd.Stdin = strings.NewReader(input.String())
		out, err := cmd.Output()
		if err != nil || strings.Count(string(out), "\n") != 64*len(patterns) {
			t.Fatalf("%s reference output: %v\n%s", compiler, err, out)
		}
		if want != "" && string(out) != want {
			t.Fatal("Clang and GCC reference outputs differ")
		}
		want = string(out)
	}
	cpp = append(cpp, strings.ReplaceAll(decisionDriver, "DECISION_EVALUATE", target)...)
	modes := []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}
	if module.RequiresNativeThreads() {
		modes = append(modes, "tsan")
	}
	checkMapNativeModes(t, cpp, input.String(), want, modes, flags...)
	t.Logf("%d inputs match handwritten C++", 64*len(patterns))
}

func TestCPPFrontendDecisionConditionsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ body, want string }{
		{`if(const x="text"){}`, "condition declaration requires"},
		{`while(const x=box(1)){break;}`, "condition declaration requires"},
		{`switch(const x=1.5){default:break;}`, "floating switch"},
		{`if(const x=1,y=2){}`, "expected ')'"},
		{`while(const x=1;true){break;}`, "expected ')'"},
		{`switch(const x){default:break;}`, "expected '='"},
		{`if(const x=1){} let after=x;`, "unknown value"},
		{`switch(let x=1){default:break;} let after=x;`, "unknown value"},
		{`while(let x=true){break;} let after=x;`, "unknown value"},
		{`while(const x=true){x=false;}`, "assignment to const"},
		{`if(const x=1;const x=2){}`, "duplicate local"},
		{`if(const x=x){}`, "before initialization"},
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+tc.body+`return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%s: expected %q, got %v\n%s\n%s", tc.body, tc.want, err, diagnostic, out)
		}
	}
}
