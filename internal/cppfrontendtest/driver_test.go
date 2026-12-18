package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendDriver(t *testing.T) {
	frontend := buildFrontend(t)
	dir := t.TempDir()
	driver := filepath.Join(dir, "driver")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", driver, "../../tools/kir-source").CombinedOutput(); err != nil {
		t.Fatalf("driver build: %v %s", err, out)
	}
	invokeDriver := func(source string, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(driver, append([]string{"-frontend", frontend}, args...)...)
		cmd.Stdin = strings.NewReader(source)
		var out, d bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &d
		if err := cmd.Run(); err != nil {
			t.Fatalf("driver: %v %s", err, d.String())
		}
		return out.Bytes()
	}
	source := `function result():int64{return 42;}`
	raw := invokeDriver(source, "-emit", "kir")
	if _, err := kir.Decode(raw); err != nil {
		t.Fatal(err)
	}
	if out := invokeDriver(source); !bytes.Contains(out, []byte("source_fn_")) {
		t.Fatal("default CPP emission missing")
	}
	path := filepath.Join(dir, "input.kirsrc")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	code := invokeDriver("", "-executable", path)
	cpp := filepath.Join(dir, "program.cpp")
	binary := filepath.Join(dir, "program")
	if err := os.WriteFile(cpp, code, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang++", "-std=c++20", "-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all", cpp, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}
	if out, err := exec.Command(binary).CombinedOutput(); err != nil || string(out) != "42\n" {
		t.Fatalf("execute: %v %s", err, out)
	}
	lib := invokeDriver(librarySource, "-library", "sample")
	header := invokeDriver(librarySource, "-library", "sample", "-header")
	libKIR := invokeDriver(librarySource, "-library", "sample", "-emit", "kir")
	m, err := kir.Decode(libKIR)
	if err != nil || !m.Library {
		t.Fatalf("library KIR: %v", err)
	}
	paths := map[string][]byte{"library.cpp": lib, "library.hpp": header, "consumer.cpp": []byte("#include \"library.hpp\"\nint main(){return sample::Add(39,2)==42 && sample::Positive(1) ? 0 : 1;}\n")}
	for name, data := range paths {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("clang++", "-std=c++20", "-O2", filepath.Join(dir, "library.cpp"), filepath.Join(dir, "consumer.cpp"), "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("link: %v %s", err, out)
	}
	if out, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("consumer: %v %s", err, out)
	}
	for _, tc := range []struct {
		source string
		args   []string
	}{{"invalid", nil}, {source, []string{"-library", "api"}}, {librarySource, []string{"-library", "std"}}, {source, []string{"-header"}}} {
		cmd := exec.Command(driver, append([]string{"-frontend", frontend}, tc.args...)...)
		cmd.Stdin = strings.NewReader(tc.source)
		var out, d bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &d
		if err := cmd.Run(); err == nil || out.Len() != 0 || d.Len() == 0 {
			t.Fatalf("invalid input produced output: %+v", tc)
		}
	}
}
