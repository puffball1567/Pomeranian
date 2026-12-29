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
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func copyCLocaleTextFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"text_api.h", "text.contracts.h", "main.pome", "pomec.json", "reference.c"} {
		data, err := os.ReadFile(filepath.Join("testdata", "c_locale_text", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// cLocaleTextWords are compared pairwise with strcoll. They mix case, UTF-8
// accented letters, an empty string, spaces and digit strings.
var cLocaleTextWords = []string{"a", "B", "b", "A", "\u00e9", "e", "abc", "ABC", "", "a b", "ab", "10", "9", "caf\u00e9", "cafe"}

// Narrow and wide classification, case mapping and collation are compared
// with C in each locale the host provides, including LC_CTYPE and
// LC_COLLATE selected independently. Both programs report which locales are
// available, so a host without a locale still compares the same output.
func TestCPPFrontendCLocaleText(t *testing.T) {
	dir := copyCLocaleTextFixture(t)
	checkCReferenceKoichiro(t, dir, filepath.Join(dir, "reference.c"))
	reference := filepath.Join(dir, "reference")
	if out, err := exec.Command("clang", "-std=c17", "-Wall", "-Wextra", "-Werror", "-I"+dir,
		filepath.Join(dir, "reference.c"), "-o", reference).CombinedOutput(); err != nil {
		t.Fatalf("compile C reference: %v\n%s", err, out)
	}
	input := strings.Join(cLocaleTextWords, "\n") + "\n"
	cmd := exec.Command(reference)
	cmd.Stdin = strings.NewReader(input)
	wantBytes, err := cmd.Output()
	if err != nil {
		t.Fatalf("C reference: %v", err)
	}
	want := string(wantBytes)
	// The C and POSIX locales are always present; an unknown name is not.
	for _, fragment := range []string{"locale C true\n", "locale POSIX true\n", "locale xx_NONE.UTF-8 false\n",
		"c -1 0 -1 -1\n", "c 65 3235 65 97\n", "c 233 0 233 233\n", "w 233 0 233 233\n"} {
		if !strings.Contains(want, fragment) {
			t.Fatalf("C reference output lacks %q", fragment)
		}
	}
	if !strings.Contains(want, "locale en_US.UTF-8 true\n") && !strings.Contains(want, "locale C.UTF-8 true\n") {
		t.Log("no UTF-8 locale is installed; only the C and POSIX locales are compared")
	}

	source := cImportOptions(t, dir, filepath.Join(dir, "program")).Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"::strcoll(", "::iswalpha(", "::towupper(", "::select_locale("} {
		if !strings.Contains(string(generated), fragment) {
			t.Errorf("missing direct C call %q", fragment)
		}
	}
	checkNativeModesWithObjects(t, generated, input, want, nil,
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, nil, "-I"+dir)
}

// setlocale returns a modifiable-looking char * that the import refuses, and
// a C string argument with an embedded NUL stops before strcoll runs.
func TestCPPFrontendCLocaleTextRejections(t *testing.T) {
	t.Run("setlocale char result", func(t *testing.T) {
		dir := copyCLocaleTextFixture(t)
		contracts := filepath.Join(dir, "text.contracts.h")
		data, err := os.ReadFile(contracts)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(contracts, append(data, "// @contract setlocale { borrows: $2 }\n"...), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(`import c { setlocale } from "ctext";
function result(): int64 { return 0; }
`), 0600); err != nil {
			t.Fatal(err)
		}
		source := cImportOptions(t, dir, filepath.Join(dir, "program")).Source
		source.Emit, source.Executable = "cpp", true
		_, err = sourcecompiler.Generate(context.Background(), source, nil)
		if err == nil || !strings.Contains(err.Error(), "unsupported C pointer char *") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("embedded NUL", func(t *testing.T) {
		dir := copyCLocaleTextFixture(t)
		if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(`import c { strcoll } from "ctext";
function result(): int64 { return int64(strcoll("a\0b", "a")); }
`), 0600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		output := filepath.Join(dir, "trap")
		source := cImportOptions(t, dir, output).Source
		source.Emit, source.Executable = "cpp", true
		source.KoichiroIncludeDirs = []string{dir}
		generated, err := sourcecompiler.GenerateChecked(ctx, source, nil)
		if err != nil {
			t.Fatal(err)
		}
		observed, err := nativefailstoptest.ObserveCPP(generated)
		if err != nil {
			t.Fatal(err)
		}
		cpp := filepath.Join(dir, "observed.cpp")
		if err := os.WriteFile(cpp, observed, 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", "-I"+dir, cpp, "-o", output).CombinedOutput(); err != nil {
			t.Fatalf("compile: %v %s", err, out)
		}
		if out, err := exec.CommandContext(ctx, output).CombinedOutput(); !nativefailstoptest.Stopped(err) || len(out) != 0 {
			t.Fatalf("expected a fail-stop: %q, %v", out, err)
		}
	})
}
