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

func testFloatingOwnerProfile(t *testing.T) {
	// No floating literals or arithmetic: a signature alone must retain IEEE guards.
	source := `function Accept(p:Ref<float32>):void{}function Keep(p:Box<float64>):Box<float64>{return p;}function result():int64{const p:SharedBox<float64>=null;return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.cpp")
	if err := os.WriteFile(path, append(append([]byte("// @koichiro\n"), cpp...), []byte("\n// @koichiro\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, nil, path)
	for _, flag := range []string{"-ffast-math", "-ffinite-math-only"} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", flag, "-c", path, "-o", filepath.Join(dir, "profile.o")).CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(out), "KIR floating-point semantics do not permit") {
			t.Fatalf("signature-only IEEE guard %s: %v %s", flag, err, out)
		}
	}
}
