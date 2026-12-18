package compiler

import (
	"bytes"
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	kinir "github.com/puffball1567/pomeranian/kir"
)

func TestKIRBranchReturnSourceDifferential(t *testing.T) {
	runKIRScalarSourceDifferential(t, "p0_freestanding_cpp_return", "cppreturn", 4)
}

func TestKIRElseIfSourceDifferential(t *testing.T) {
	runKIRScalarSourceDifferential(t, "p0_freestanding_cpp_else_if", "cppelseif", 6)
}

func TestKIRIfInitializerSourceDifferential(t *testing.T) {
	runKIRScalarSourceDifferential(t, "p0_freestanding_cpp_if_init", "cppifinit", 8)
}

func runKIRScalarSourceDifferential(t *testing.T, fixtureName, packageName string, paths int) {
	t.Helper()
	values := []int32{0, 1, -1, 127, -128, 32767, -32768, 2147483647, -2147483648}
	rng := rand.New(rand.NewSource(9117))
	for i := 0; i < 64; i++ {
		values = append(values, int32(rng.Uint32()))
	}
	var input strings.Builder
	for _, v := range values {
		for p := 0; p < paths; p++ {
			fmt.Fprintf(&input, "%d %d\n", v, p)
		}
	}
	goHarness := "\nfunc main() { r:=bufio.NewReader(os.Stdin); w:=bufio.NewWriter(os.Stdout); defer w.Flush(); for { var v int32; var p uint32; if _,err:=fmt.Fscan(r,&v,&p);err!=nil{return}; fmt.Fprintln(w,Evaluate(v,p)) } }\n"
	cppHarness := func(symbol string) string {
		return fmt.Sprintf("\n#include <cstdio>\nint main() { long long v; unsigned p; while (std::scanf(\"%%lld %%u\", &v, &p)==2) std::printf(\"%%lld\\n\", static_cast<long long>(%s(static_cast<std::int32_t>(v),p))); }\n", symbol)
	}
	runKIRSourceDifferential(t, fixtureName, packageName, input.String(), goHarness, cppHarness)
}

func runKIRSourceDifferential(t *testing.T, fixtureName, packageName, input, goHarness string, cppHarness func(string) string, nimHarness ...string) {
	t.Helper()
	if _, err := exec.LookPath("c++"); err != nil {
		t.Skip("C++ compiler is not installed")
	}
	fixture := filepath.Join("testdata", fixtureName)
	dir := t.TempDir()
	profile := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, filepath.Join(dir, "build"), BuildOptions{
		Backend: BackendDirectCPP, TargetProfilePath: profile,
	})
	if len(diagnostics) != 0 {
		t.Fatal(formatDiagnostics(diagnostics))
	}
	encoded, err := os.ReadFile(artifacts.KIR)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kinir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kinir.Encode(m)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatalf("KIR roundtrip: %v", err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing from source-lowered KIR")
	}

	runGo := func(name string, code []byte) []byte {
		t.Helper()
		code = bytes.Replace(code, []byte("package main\n"), []byte("package main\nimport (\"fmt\";\"os\";\"bufio\")\n"), 1)
		path := filepath.Join(dir, name+".go")
		if err := os.WriteFile(path, append(code, goHarness...), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", path)
		cmd.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, "gocache"))
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return out
	}
	source, err := os.ReadFile(filepath.Join(fixture, "core.go"))
	if err != nil {
		t.Fatal(err)
	}
	want := runGo("handwritten", bytes.Replace(source, []byte("package "+packageName), []byte("package main"), 1))
	for _, harness := range nimHarness {
		t.Run("Nim", func(t *testing.T) {
			if _, err := exec.LookPath("nim"); err != nil {
				t.Skip("Nim unavailable")
			}
			loaded := sourceOutputProfile(t)
			result, diagnostics := compileDir(fixture, &loaded)
			if len(diagnostics) != 0 {
				t.Fatal(formatDiagnostics(diagnostics))
			}
			path, binary := filepath.Join(dir, "runtime.nim"), filepath.Join(dir, "runtime-nim")
			if err := os.WriteFile(path, append(result.NimSource, harness...), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("nim", "c", "--mm:none", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(dir, "nimcache"), "--out:"+binary, path)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile Nim: %v\n%s", err, out)
			}
			cmd = exec.Command(binary)
			cmd.Stdin = strings.NewReader(input)
			if out, err := cmd.CombinedOutput(); err != nil || !bytes.Equal(out, want) {
				t.Fatalf("Nim differs: %v\n%s", err, differentialOutputSummary(input, out, want))
			}
		})
	}
	generated, err := kinir.EmitGo(m, "main")
	if err != nil {
		t.Fatal(err)
	}
	if got := runGo("generated", generated); !bytes.Equal(got, want) {
		t.Fatalf("generated Go differs: %s", differentialOutputSummary(input, got, want))
	}
	cpp, err := os.ReadFile(artifacts.FreestandingCPPSource)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, cppHarness(symbol)...)
	path := filepath.Join(dir, "runtime.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []struct{ name, compiler, opt, sanitizer string }{
		{"-O0", "c++", "-O0", ""}, {"-O2", "c++", "-O2", ""},
		{"Valgrind", "c++", "-O0", ""}, {"ASan", "g++", "-O1", "address"},
		{"UBSan", "clang++", "-O1", "undefined"}, {"LSan", "clang++", "-O0", "leak"},
	} {
		t.Run(variant.name, func(t *testing.T) {
			if variant.name == "LSan" && os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
				t.Skip("standalone LSan is separated")
			}
			if _, err := exec.LookPath(variant.compiler); err != nil {
				t.Skipf("%s unavailable", variant.compiler)
			}
			if variant.name == "Valgrind" {
				if _, err := exec.LookPath("valgrind"); err != nil {
					t.Skip("Valgrind unavailable")
				}
			}
			binary := filepath.Join(dir, "runtime"+variant.name)
			args := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-fno-exceptions", "-fno-rtti", "-fno-omit-frame-pointer", variant.opt}
			if variant.sanitizer != "" {
				args = append(args, "-fsanitize="+variant.sanitizer, "-fno-sanitize-recover=all")
			}
			if variant.sanitizer == "leak" {
				args = append(args, "-fno-pie", "-no-pie")
			}
			args = append(args, path, "-o", binary)
			cmd := exec.Command(variant.compiler, args...)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("C++ compile: %v\n%s", err, out)
			}
			cmd = exec.Command(binary)
			if variant.name == "Valgrind" {
				cmd = exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Stdin = strings.NewReader(input)
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23:verbosity=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if variant.name == "LSan" && err != nil && strings.Contains(stderr.String(), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan blocked by ptrace; no leak-free evidence")
			}
			if err != nil || !bytes.Equal(stdout.Bytes(), want) {
				t.Fatalf("C++ differs: %v\n%s\n%s", err, stderr.String(), differentialOutputSummary(input, stdout.Bytes(), want))
			}
		})
	}
	// Direct C has its own narrower gate; broadening the shared inventory must
	// not silently claim that this backend accepts early returns too.
	ir, err := os.ReadFile(artifacts.FreestandingIR)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := emitFreestandingDirectC(ir); err == nil {
		t.Fatal("Direct C unexpectedly accepted branch returns")
	}
	t.Logf("KIR=%s C++=%s", artifacts.KIRDigest, artifacts.FreestandingCPPDigest)
	t.Logf("%d runtime inputs: handwritten Go = KIR Go; C++ results are recorded per subtest", strings.Count(input, "\n"))
}

func differentialOutputSummary(input string, got, want []byte) string {
	inputs := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	actual := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n")
	expected := strings.Split(strings.TrimSuffix(string(want), "\n"), "\n")
	for i := 0; i < len(expected); i++ {
		if i >= len(actual) || actual[i] != expected[i] {
			value, record := "<missing>", "<no input>"
			if i < len(actual) {
				value = actual[i]
			}
			if i < len(inputs) {
				record = inputs[i]
			}
			return fmt.Sprintf("first mismatch at input %d (%s): got %q, want %q; output bytes %d/%d", i+1, record, value, expected[i], len(got), len(want))
		}
	}
	return fmt.Sprintf("output bytes %d/%d (including trailing output)", len(got), len(want))
}
