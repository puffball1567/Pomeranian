package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The client includes only the public header and links a separately compiled object.
func checkNativeLibraryClient(t *testing.T, dir, input, want string, extraFlags ...string) {
	t.Helper()
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			flags := []string{"-std=c++20", "-fno-pie", "-gdwarf-4"}
			flags = appendNativeTestFlags(flags, mode, extraFlags)
			switch mode {
			case "O0", "O2":
				flags = append(flags, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				flags = append(flags, "-O1", "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				flags = append(flags, "-O1", "-fsanitize=leak")
			default:
				flags = append(flags, "-O1")
			}
			// Compile each translation unit separately, then link the public API.
			for _, unit := range []string{"library", "client"} {
				args := append(append([]string{}, flags...), "-c", filepath.Join(dir, unit+".cpp"), "-o", filepath.Join(dir, unit+".o"))
				if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
					t.Fatalf("compile %s: %v %s", unit, err, out)
				}
			}
			binary := filepath.Join(dir, mode)
			args := append(append([]string{}, flags...), "-no-pie", filepath.Join(dir, "library.o"), filepath.Join(dir, "client.o"), "-o", binary)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("link: %v %s", err, out)
			}
			cmd := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			cmd.Stdin = strings.NewReader(input)
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != want {
				t.Fatalf("native library mismatch: %v; got %d bytes, want %d\n%s", err, len(out), len(want), out)
			}
		})
	}
}
