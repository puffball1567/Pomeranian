package kirbridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func checkNativeDifferential(t *testing.T, fixture, oracleFile, inputType string, values []int64, selectors int) {
	t.Helper()
	m, err := CheckAndLower([]string{filepath.Join("testdata", fixture)}, "result")
	if err != nil {
		t.Fatal(err)
	}
	encoded, summary, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("KIR roundtrip changed")
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	var input strings.Builder
	for _, v := range values {
		for p := 0; p < selectors; p++ {
			fmt.Fprintf(&input, "%d %d\n", v, p)
		}
	}
	dir := t.TempDir()
	harness := `func main(){r:=bufio.NewReader(os.Stdin);w:=bufio.NewWriter(os.Stdout);defer w.Flush();fmt.Fprintln(w,result());for{var x ` + inputType + `;var mode uint32;if _,err:=fmt.Fscan(r,&x,&mode);err!=nil{return};fmt.Fprintln(w,Evaluate(x,mode))}}`
	runGo := func(name string, code []byte) []byte {
		t.Helper()
		code = bytes.Replace(code, []byte("package main"), []byte("package main\nimport (\"os\";\"fmt\";\"bufio\")"), 1)
		path := filepath.Join(dir, name+".go")
		if err := os.WriteFile(path, append(code, []byte("\n"+harness)...), 0600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		// Build first, then execute the binary directly: cancelling `go run`
		// alone can leave its child alive if a generated loop fails to stop.
		binary := filepath.Join(dir, name+"-go")
		if out, err := exec.CommandContext(ctx, "go", "build", "-o", binary, path).CombinedOutput(); err != nil {
			t.Fatalf("%s build: %v\n%s", name, err, out)
		}
		cmd := exec.CommandContext(ctx, binary)
		cmd.Stdin = strings.NewReader(input.String())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return out
	}
	oracle, err := os.ReadFile(filepath.Join("testdata", oracleFile))
	if err != nil {
		t.Fatal(err)
	}
	want := runGo("oracle", oracle)
	if got := bytes.Count(want, []byte("\n")); got != len(values)*selectors+1 {
		t.Fatalf("oracle produced %d results, want %d", got, len(values)*selectors+1)
	}
	generated, err := kir.EmitGo(m, "main")
	if err != nil {
		t.Fatal(err)
	}
	if got := runGo("generated", generated); !bytes.Equal(got, want) {
		actual, expected := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
		for i := 0; i < len(actual) && i < len(expected); i++ {
			if actual[i] != expected[i] {
				if i == 0 {
					t.Fatalf("entry: got %s, want %s", actual[i], expected[i])
				}
				t.Fatalf("input %d mode %d: got %s, want %s", values[(i-1)/selectors], (i-1)%selectors, actual[i], expected[i])
			}
		}
		t.Fatal("KIR Go differs from handwritten Go")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cppDigest := fmt.Sprintf("sha256:%x", sha256.Sum256(cpp))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <cstdio>\nint main(){std::printf(\"%%lld\\n\",static_cast<long long>(%s()));long long x;unsigned mode;while(std::scanf(\"%%lld %%u\",&x,&mode)==2)std::printf(\"%%lld\\n\",static_cast<long long>(%s(static_cast<std::%s_t>(x),mode)));}\n", m.Entry, symbol, inputType))...)
	path := filepath.Join(dir, "main.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []struct{ name, compiler, opt, sanitizer string }{{"O0", "c++", "-O0", ""}, {"O2", "c++", "-O2", ""}, {"Valgrind", "c++", "-O0", ""}, {"ASan", "g++", "-O1", "address"}, {"UBSan", "clang++", "-O1", "undefined"}, {"LSan", "clang++", "-O0", "leak"}} {
		t.Run(variant.name, func(t *testing.T) {
			if variant.name == "LSan" && os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
				t.Skip("standalone LSan separated")
			}
			if _, err := exec.LookPath(variant.compiler); err != nil {
				t.Skip("compiler unavailable")
			}
			if variant.name == "Valgrind" {
				if _, err := exec.LookPath("valgrind"); err != nil {
					t.Skip("Valgrind unavailable")
				}
			}
			binary := filepath.Join(dir, variant.name)
			args := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-fno-exceptions", "-fno-rtti", "-fno-omit-frame-pointer", variant.opt}
			if variant.sanitizer != "" {
				args = append(args, "-fsanitize="+variant.sanitizer, "-fno-sanitize-recover=all")
			}
			if variant.name == "LSan" && runtime.GOOS == "linux" {
				// Clang 14's PIE LSan runtime also crashed on an empty program
				// in this environment. Keep instrumentation, use non-PIE, and
				// require a positive leak-detection control before claiming safety.
				args = append(args, "-fno-pie", "-no-pie")
				checkLSanControl(t, dir, variant.compiler, args)
			}
			args = append(args, path, "-o", binary)
			if out, err := exec.Command(variant.compiler, args...).CombinedOutput(); err != nil {
				t.Fatalf("compile: %v\n%s", err, out)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary)
			if variant.name == "Valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23:verbosity=1")
			cmd.Stdin = strings.NewReader(input.String())
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if variant.name == "LSan" && err != nil && strings.Contains(stderr.String(), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan blocked by ptrace; no leak-free evidence")
			}
			if err != nil || !bytes.Equal(stdout.Bytes(), want) {
				t.Fatalf("native mismatch: %v; bytes %d/%d\n%s", err, stdout.Len(), len(want), stderr.String())
			}
		})
	}
	t.Logf("%d inputs plus entry probe (%s): Kinmokusei source -> checked AST -> KIR -> Go/C++; KIR %s; C++ %s", len(values)*selectors, fixture, summary.Digest, cppDigest)
}

func checkLSanControl(t *testing.T, dir, compiler string, flags []string) {
	t.Helper()
	source := filepath.Join(dir, "leak-control.cpp")
	binary := filepath.Join(dir, "leak-control")
	code := "#include <cstdlib>\n__attribute__((noinline)) void leak(){void* p=std::malloc(32);asm volatile(\"\"::\"r\"(p):\"memory\");}\nint main(){leak();}\n"
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	args := append(append([]string(nil), flags...), source, "-o", binary)
	if out, err := exec.Command(compiler, args...).CombinedOutput(); err != nil {
		t.Fatalf("LSan control compile: %v\n%s", err, out)
	}
	cmd := exec.Command(binary)
	cmd.Env = append(os.Environ(), "LSAN_OPTIONS=exitcode=23:verbosity=1")
	out, err := cmd.CombinedOutput()
	if err != nil && strings.Contains(string(out), "LeakSanitizer does not work under ptrace") {
		t.Skip("LSan control blocked by ptrace; no leak-free evidence")
	}
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 23 || !strings.Contains(string(out), "32 byte(s) leaked") {
		t.Fatalf("LSan did not detect the deliberate leak: %v\n%s", err, out)
	}
	t.Log("LSan positive control detected 32 leaked bytes (expected exit 23)")
}
