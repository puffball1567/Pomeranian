package kir

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPP20FixedWidthHelpers(t *testing.T) {
	checks, err := os.ReadFile("testdata/scalar_cpp20.cpp")
	if err != nil {
		t.Fatal(err)
	}
	source := "// @koichiro file\n// @spatial file\n// @initcheck file\n// @refcheck file\n" +
		cppPrelude + cppArrayPrelude + cppFixedArrayAccess(false) + string(checks)
	checkCPPScalarSource(t, source)
	for _, compiler := range []string{"clang++", "g++"} {
		t.Run(compiler, func(t *testing.T) {
			binary := buildStandaloneCPP(t, []byte(source), compiler, []string{"-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all"})
			if out, err := exec.Command(binary).CombinedOutput(); err != nil {
				t.Fatalf("fixed-width integer comparison: %v\n%s", err, out)
			}
		})
	}
}

func TestCPPScalarCallForwarding(t *testing.T) {
	parameter := Value{Name: "x", Type: TypeU32}
	functions := map[string]Function{
		"inner": {Symbol: "inner", Result: TypeU32},
		"outer": {Symbol: "outer", Result: TypeU32, Parameters: []Value{parameter}},
		"pair":  {Symbol: "pair", Result: TypeU32, Parameters: []Value{parameter, {Name: "y", Type: TypeU32}}},
	}
	child := ownedCall("inner", TypeU32)
	direct := ownedCall("outer", TypeU32, child)
	got, err := emitCPPExpression(direct, nil, functions)
	if err != nil || got != "outer(inner())" {
		t.Fatalf("unexpected scalar forwarding: %v %s", err, got)
	}
	pair := ownedCall("pair", TypeU32, child, child)
	got, err = emitCPPExpression(pair, nil, functions)
	if err != nil || strings.Count(got, "inner()") != 2 || !strings.Contains(got, "kir_ordered0") || !strings.Contains(got, "kir_ordered1") {
		t.Fatalf("lost ordered sibling calls: %v %s", err, got)
	}
	inner := functions["inner"]
	inner.Throws = true
	functions["inner"] = inner
	if cppForwardScalarCall(direct, functions) {
		t.Fatal("forwarded a throwing function")
	}
	inner.Throws = false
	functions["inner"] = inner
	functions["outer"].Parameters[0].CPPAlias = "const-lvalue"
	if cppForwardScalarCall(direct, functions) {
		t.Fatal("forwarded into a reference parameter")
	}
}

func checkCPPScalarSource(t *testing.T, source string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "integer.cpp")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	checkGeneratedCPPTestKoichiro(t, path)
}
