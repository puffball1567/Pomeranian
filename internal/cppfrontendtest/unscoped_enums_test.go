package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendUnscopedEnums(t *testing.T) {
	checkUnscopedEnums(t, "main.pome", "reference.cpp", "-128\n42\n-128\n42\n65535\n-128\n10\n20\n30\n255\n")
}

func TestCPPFrontendUnscopedEnumOperators(t *testing.T) {
	checkUnscopedEnums(t, "operators.pome", "operators.cpp", "65536\n-86\n128\n-43\n672\n15\n1\n1\n1\n0\n42\n")
}

func checkUnscopedEnums(t *testing.T, entry, native, want string) {
	t.Helper()
	dir := filepath.Join("testdata", "unscoped_enums")
	source := automaticEnumSource(t, dir)
	source.SourceFile = filepath.Join(filepath.Dir(source.SourceFile), entry)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	generated, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := os.ReadFile(filepath.Join(dir, native))
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range []struct {
		name string
		code []byte
	}{{"reference", reference}, {"generated", generated}} {
		t.Run(client.name, func(t *testing.T) {
			checkMapNativeModes(t, client.code, "", want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+dir)
		})
	}
}

func TestCPPFrontendUnscopedEnumRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "unscoped_enums"))
	source.ModuleRoot = t.TempDir()
	source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
	for _, tc := range []struct{ name, body, want string }{
		{"number to enum", "const bad: State = 42;", "type mismatch"},
		{"other enum", "echo(Port.Last);", "call argument type mismatch"},
		{"scoped argument", "widen(Strict.Ready);", "call argument type mismatch"},
		{"scoped label", "switch(State.Idle){ case Strict.Ready: break; }", "switch case type mismatch"},
		{"narrow label", "switch(State.Idle){ case 2147483648: break; }", "literal out of range"},
		{"negative unsigned label", "switch(Wide.Top){ case -1: break; }", "literal out of range"},
		{"scoped arithmetic", "const bad = Strict.Ready + 1;", "native enum comparison"},
		{"different identities", "const bad = State.Ready | Port.Last;", "native enum comparison"},
		{"scoped complement", "const bad = ~Strict.Ready;", "invalid unary operand"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := `import cpp { State, Strict, Port, Wide, widen } from "device";
import cpp { echo } from "view";
function result(): int64_t { ` + tc.body + ` return 0; }`
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output, got %v", tc.want, err)
			}
		})
	}
}
