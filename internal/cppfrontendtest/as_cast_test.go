package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendAsCastDifferential(t *testing.T) {
	const fixture = "testdata/as_cast"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{
		"main.kirsrc":  string(source),
		"types.kirsrc": "export type Byte = uint8\n",
	}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := fixture + "_reference.cpp"
	checkNativeOwnerKoichiro(t, reference)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", reference, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil {
		t.Fatal(err)
	}
	stderr := ""
	checkNativeModes(t, cpp, "", string(want), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendAsCastRejections(t *testing.T) {
	for _, test := range []struct{ expression, diagnostic string }{
		{`1.25 as int64`, "use tryInteger"},
		{`true as int64`, "numeric conversion"},
		{`"1" as int64`, "numeric conversion"},
		{`1 as boolean`, "numeric conversion"},
		{`1 as Missing`, "expected value type"},
		{`1 as const`, "expected value type"},
	} {
		t.Run(test.expression, func(t *testing.T) {
			source := `function result(): int64 { const value = ` + test.expression + `; return 0; }`
			_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: buildFrontend(t), Emit: "kir",
			}, strings.NewReader(source))
			if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
				t.Fatalf("diagnostic: got %v, want %q", err, test.diagnostic)
			}
		})
	}
}
