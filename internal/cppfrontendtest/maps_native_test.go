package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkMapNativeModes(t *testing.T, cpp []byte, input, want string, modes []string, extraFlags ...string) {
	t.Helper()
	checkNativeModes(t, cpp, input, want, nil, modes, extraFlags...)
}

func checkNativeModes(t *testing.T, cpp []byte, input, want string, wantStderr *string, modes []string, extraFlags ...string) {
	t.Helper()
	checkNativeModesWithObjects(t, cpp, input, want, wantStderr, modes, nil, extraFlags...)
}

func checkNativeModesWithObjects(t *testing.T, cpp []byte, input, want string, wantStderr *string, modes, objects []string, extraFlags ...string) {
	t.Helper()
	checkNativeCasesWithObjects(t, cpp, []nativeProgramCase{{input: input, want: want, wantStderr: wantStderr}}, modes, objects, extraFlags...)
}

type nativeProgramCase struct {
	name, input, want string
	wantStderr        *string
}

func checkNativeCasesWithObjects(t *testing.T, cpp []byte, cases []nativeProgramCase, modes, objects []string, extraFlags ...string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "map.cpp")
	if err := os.WriteFile(path, append([]byte("// @koichiro\n"), cpp...), 0600); err != nil {
		t.Fatal(err)
	}
	checkStart := time.Now()
	checkNativeOwnerKoichiroFlags(t, extraFlags, path)
	nativeTestTimings.check.record(checkStart)
	runNativeTestModes(t, modes, func(t *testing.T, mode string) {
		compiler := "clang++"
		if mode == "gcc" || mode == "tsan" {
			compiler = "g++"
		}
		if mode == "lsan" {
			requireLSanRuntime(t)
		}
		var launcher []string
		if mode == "tsan" {
			launcher = requireTaskTSan(t)
		}
		flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", "-gdwarf-4", "-fno-pie", "-no-pie"}
		flags = appendNativeTestFlags(flags, mode, extraFlags)
		switch mode {
		case "O0":
			flags = append(flags, "-O0", "-fsanitize=undefined", "-fno-sanitize-recover=all")
		case "O2", "gcc":
			flags = append(flags, "-fsanitize=undefined", "-fno-sanitize-recover=all")
		case "asan", "asan-O0":
			flags = append(flags, "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			if mode == "asan-O0" {
				flags = append(flags, "-O0")
			}
		case "lsan":
			flags = append(flags, "-fsanitize=leak")
		case "tsan":
			flags = append(flags, "-fsanitize=thread", "-fno-sanitize-recover=all")
		case "valgrind", "valgrind-O0":
			if mode == "valgrind-O0" {
				flags = append(flags, "-O0")
			}
		default:
			t.Fatal("unknown native mode")
		}
		binary := filepath.Join(dir, "map-"+mode)
		// Optimizing the full nested-storage matrix under UBSan can take
		// several minutes. Keep the program's runtime budget separate.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		args := append(flags, path)
		args = append(args, objects...)
		compileStart := time.Now()
		out, err := exec.CommandContext(ctx, compiler, append(args, "-o", binary)...).CombinedOutput()
		nativeTestTimings.compile.record(compileStart)
		compileDeadline := ctx.Err()
		cancel()
		if err != nil {
			t.Fatalf("compile: %v (deadline: %v) %s", err, compileDeadline, out)
		}
		for _, test := range cases {
			if test.name == "" {
				runNativeProgramCase(t, binary, mode, launcher, test)
				continue
			}
			t.Run(test.name, func(t *testing.T) {
				runNativeProgramCase(t, binary, mode, launcher, test)
			})
		}
	})
}

func runNativeProgramCase(t *testing.T, binary, mode string, launcher []string, test nativeProgramCase) {
	t.Helper()
	input, want, wantStderr := test.input, test.want, test.wantStderr
	valgrind := mode == "valgrind" || mode == "valgrind-O0"
	runBudget := time.Minute
	if valgrind {
		// Memcheck instruments every access, including large output matrices.
		runBudget = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), runBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	if mode == "tsan" {
		cmd = exec.CommandContext(ctx, launcher[0], append(launcher[1:], binary)...)
	}
	if valgrind {
		cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
	}
	cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23", "TSAN_OPTIONS=halt_on_error=1:exitcode=66")
	cmd.Stdin = strings.NewReader(input)
	defer nativeTestTimings.execute.record(time.Now())
	if wantStderr != nil {
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if ctx.Err() != nil {
			t.Fatalf("%s runtime exceeded %s: %v", mode, runBudget, ctx.Err())
		}
		if err != nil || stdout.String() != want || stderr.String() != *wantStderr {
			t.Fatalf("runtime: %v\nstdout: got %q want %q\nstderr: got %q want %q",
				err, stdout.String(), want, stderr.String(), *wantStderr)
		}
		return
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s runtime exceeded %s: %v", mode, runBudget, ctx.Err())
	}
	if err != nil || string(out) != want {
		got, expected := strings.Split(string(out), "\n"), strings.Split(want, "\n")
		for i := range expected {
			if i >= len(got) {
				break
			}
			if got[i] != expected[i] {
				t.Fatalf("row %d: %v\ngot %s\nwant %s", i, err, got[i], expected[i])
			}
		}
		t.Fatalf("runtime: %v %s", err, out)
	}
}
