package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendRefcountedImport(t *testing.T) {
	root, err := filepath.Abs("../../examples/koichiro-checks/native-refcounted")
	if err != nil {
		t.Fatal(err)
	}
	input, err := os.ReadFile(filepath.Join(root, "main.pome"))
	if err != nil {
		t.Fatal(err)
	}
	options := sourcecompiler.Options{Emit: "cpp", CPPBindings: filepath.Join(root, "bindings.json"), Koichiro: os.Getenv("KIR_KOICHIRO")}
	source := string(input)
	module := verifiedSourceModule(t, source, options)
	evidence, err := kir.CPPImportEvidence(module)
	if err != nil || len(evidence) != 3 {
		t.Fatalf("reference-count contracts missing from KIR: %+v, %v", evidence, err)
	}
	for _, checked := range evidence {
		if c := checked.Refcounted; c == nil || c.Type != "NativeBuffer" || c.Count != "refs" ||
			c.Retain != "retain_buffer" || c.Release != "release_buffer" || c.Destroy != "destroy_buffer" {
			t.Fatalf("wrong reference-count contract: %+v", c)
		}
	}
	options.Executable = true
	cpp, err := generateCPPImport(t, source, options)
	if err != nil || strings.Count(string(cpp), "// @refcounted NativeBuffer") != 1 {
		t.Fatalf("expected one native record annotation: %v", err)
	}
	checkNativeOwnerProgram(t, cpp)
	reference := filepath.Join(root, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	binary := filepath.Join(t.TempDir(), "reference")
	if log, err := exec.Command("clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", reference, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("reference build: %v\n%s", err, log)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || string(want) != "42\n" {
		t.Fatalf("reference result: %q, %v", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2"})

	for _, tc := range []struct{ from, to, diagnostic string }{
		{"count: refs", "count: refs, count: refs", "unknown or duplicate @refcounted field"},
		{"count: refs, ", "", "@refcounted requires count, retain and release"},
		{"Read as read", "Read as read, ReadOne", "@refcounted requires one C++ import selection"},
		{`import cpp { Read as read } from "buffers"`, "function read(): uint64 { return 42 }", "@refcounted requires import cpp"},
	} {
		bad := strings.Replace(source, tc.from, tc.to, 1)
		if _, err := generateCPPImport(t, bad, options); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("expected %s, got %v", tc.diagnostic, err)
		}
	}
}
