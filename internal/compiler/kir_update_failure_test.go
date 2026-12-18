package compiler

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	kinir "github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func TestKIRScalarUpdateFailuresMatch(t *testing.T) {
	runKIRScalarFailures(t, "p0_freestanding_cpp_updates", "cppupdates", []scalarFailure{
		{"FailDiv", 0}, {"FailRem", 0}, {"FailLeft", -1}, {"FailRight", -1},
	})
}

func TestKIRScalarAssignmentFailuresMatch(t *testing.T) {
	runKIRScalarFailures(t, "p0_freestanding_cpp_assignment", "cppassignment", []scalarFailure{
		{"FailDiscard", 0}, {"FailParallelDiscard", 0}, {"FailDiscardShift", -1},
	})
}

type scalarFailure struct {
	name    string
	operand int
}

func runKIRScalarFailures(t *testing.T, fixtureName, packageName string, cases []scalarFailure) {
	t.Helper()
	if _, err := exec.LookPath("c++"); err != nil {
		t.Skip("C++ unavailable")
	}
	dir := t.TempDir()
	fixture := filepath.Join("testdata", fixtureName)
	profile := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, filepath.Join(dir, "build"), BuildOptions{
		Backend: BackendDirectCPP, TargetProfilePath: profile,
	})
	if len(diagnostics) != 0 {
		t.Fatal(formatDiagnostics(diagnostics))
	}
	encoded, err := os.ReadFile(artifacts.KIR)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kinir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := kinir.EmitGo(m, "main")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(fixture, "core.go"))
	if err != nil {
		t.Fatal(err)
	}
	source = bytes.Replace(source, []byte("package "+packageName), []byte("package main"), 1)
	goHarness := `
func probe(f func(int32,int32) int32, operand int32) {
  defer func() { if p:=recover(); p!=nil { fmt.Println(p) } }()
  fmt.Println("unexpected return", f(7,operand))
}
`
	goHarness += "func main() {\n"
	var want []byte
	for _, tc := range cases {
		goHarness += fmt.Sprintf("probe(%s,%d)\n", tc.name, tc.operand)
		message := "runtime error: integer divide by zero\n"
		if tc.operand < 0 {
			message = "runtime error: negative shift amount\n"
		}
		want = append(want, message...)
	}
	goHarness += "}\n"
	for _, program := range []struct {
		name string
		code []byte
	}{{"handwritten", source}, {"generated", generated}} {
		code := bytes.Replace(program.code, []byte("package main\n"), []byte("package main\nimport \"fmt\"\n"), 1)
		path := filepath.Join(dir, program.name+".go")
		if err := os.WriteFile(path, append(code, goHarness...), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", path)
		cmd.Env = os.Environ()
		if os.Getenv("GOCACHE") == "" {
			cmd.Env = append(cmd.Env, "GOCACHE="+filepath.Join(dir, "gocache"))
		}
		if out, err := cmd.CombinedOutput(); err != nil || !bytes.Equal(out, want) {
			t.Fatalf("%s Go panic behavior: %v\n%s", program.name, err, out)
		}
	}
	cpp, err := os.ReadFile(artifacts.FreestandingCPPSource)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err = nativefailstoptest.ObserveCPP(cpp)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var dispatch strings.Builder
	dispatch.WriteString("\n#include <cstdio>\nint main() { unsigned selector; if (std::scanf(\"%u\", &selector)!=1) return 99;\n")
	for i, tc := range cases {
		if symbols[tc.name] == "" {
			t.Fatalf("missing failure function %s", tc.name)
		}
		fmt.Fprintf(&dispatch, "if (selector == %d) return int(%s(7, %d));\n", i, symbols[tc.name], tc.operand)
	}
	dispatch.WriteString("return 99; }\n")
	cppPath := filepath.Join(dir, "failure.cpp")
	if err := os.WriteFile(cppPath, append(cpp, dispatch.String()...), 0600); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		t.Run(opt, func(t *testing.T) {
			binary := filepath.Join(dir, "failure"+opt)
			cmd := exec.Command("c++", "-std=c++20", "-Wall", "-Wextra", "-Werror", opt, cppPath, "-o", binary)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile: %v\n%s", err, out)
			}
			for i := range cases {
				cmd := exec.Command(binary)
				cmd.Stdin = strings.NewReader(fmt.Sprintf("%d\n", i))
				out, err := cmd.CombinedOutput()
				if !nativefailstoptest.Stopped(err) {
					t.Fatalf("case %d was not the observed stop: %v\n%s", i, err, out)
				}
			}
		})
	}
}
