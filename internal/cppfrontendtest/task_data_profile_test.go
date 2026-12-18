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

func testTaskDataProfile(t *testing.T) {
	source := `type P={items:[0]{value:float64},nested:{value:float32}};function Unused(t:Task<P>):void{}function result():int64{return 0;}`
	checkConcurrencyDataProfile(t, source)
}

func checkConcurrencyDataProfile(t *testing.T, source string) {
	t.Helper()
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
	for _, flag := range []string{"", "-ffast-math", "-ffinite-math-only"} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		args := []string{"-std=c++20", "-pthread", "-Wall", "-Wextra", "-Werror", "-c", path, "-o", filepath.Join(d, "profile.o")}
		if flag != "" {
			args = append(args, flag)
		}
		out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput()
		cancel()
		if flag == "" {
			if err != nil {
				t.Fatalf("signature-only copied data type dependencies: %v %s", err, out)
			}
		} else if err == nil || !strings.Contains(string(out), "floating-point semantics do not permit") {
			t.Fatalf("IEEE guard %s: %v %s", flag, err, out)
		}
	}
}
