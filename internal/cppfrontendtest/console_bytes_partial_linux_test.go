package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendConsoleBytesPartialIO(t *testing.T) {
	const fixture = "testdata/console_bytes_partial"
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: fixture + ".kirsrc", Emit: "cpp",
		Library: "console_probe", Koichiro: os.Getenv("KIR_KOICHIRO"),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	generated, binary := filepath.Join(dir, "bindings.cpp"), filepath.Join(dir, "probe")
	if err := os.WriteFile(generated, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	adapter := fixture + ".cpp"
	checkNativeOwnerKoichiro(t, adapter)
	command := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
		"-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie",
		adapter, generated, "-o", binary)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build partial I/O probe: %v\n%s", err, output)
	}
	command = exec.CommandContext(ctx, binary)
	command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1")
	if output, err := command.CombinedOutput(); err != nil || string(output) != "3 preserved bytes, 2 accepted bytes\n" {
		t.Fatalf("partial I/O probe: %v, output %q", err, output)
	}
}
