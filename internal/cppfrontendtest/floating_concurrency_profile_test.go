package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testFloatingConcurrencyProfile(t *testing.T) {
	source := `function Accept(p:Channel<float32>):void{}function Inspect(p:Task<float64>):void{}function result():int64{const a:Task<float64>=null;const b:Channel<float32>=null;return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	path := filepath.Join(d, "profile.cpp")
	if err := os.WriteFile(path, append(append([]byte("// @koichiro\n"), cpp...), []byte("\n// @koichiro\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-pthread"}, path)
	for _, flag := range []string{"-ffast-math", "-ffinite-math-only"} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-pthread", flag, "-c", path, "-o", filepath.Join(d, "profile.o")).CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(out), "KIR floating-point semantics do not permit") {
			t.Fatalf("floating signature guard %s: %v %s", flag, err, out)
		}
	}
}
