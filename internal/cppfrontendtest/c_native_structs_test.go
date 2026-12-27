package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// A struct listed in nativeStructs crosses by value as the declared C type.
// The program and a handwritten C reference use the same header and a
// separately compiled C implementation; their outputs must agree.
func TestCPPFrontendCNativeStructs(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"api.h", "api.c", "main.pome", "pomec.json", "reference.c"} {
		data, err := os.ReadFile(filepath.Join("testdata", "c_native_structs", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"))
	reference := filepath.Join(dir, "reference")
	if out, err := exec.Command("clang", "-std=c11", "-Wall", "-Wextra", "-Werror", "-I"+dir,
		filepath.Join(dir, "reference.c"), object, "-o", reference).CombinedOutput(); err != nil {
		t.Fatalf("reference: %v\n%s", err, out)
	}
	want, err := exec.Command(reference).Output()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "program")
	opts := cImportOptions(t, dir, output)
	ctx := context.Background()
	if err := nativebuild.Build(ctx, opts, os.Stderr); err != nil {
		t.Fatal(err)
	}
	if got, err := exec.Command(output).Output(); err != nil || string(got) != string(want) {
		t.Fatalf("got %q, %v; handwritten C printed %q", got, err, want)
	}
	source := opts.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, wanted := range []string{
		"inline ::Reading call_adjust_reading(::Reading p0, std::uint32_t p1) noexcept",
		"::Reading{.tag = ", "kir_bit_field_value<std::uint32_t>(",
		"\"C record layout mismatch: offset of struct Reading.total\"",
	} {
		if !strings.Contains(text, wanted) {
			t.Errorf("generated C++ lacks %q", wanted)
		}
	}
	if strings.Contains(text, "kir_native_struct_") {
		t.Error("an imported C struct must not be redefined")
	}
	checkNativeModesWithObjects(t, generated, "", string(want), nil, []string{"asan", "valgrind"}, []string{object}, "-I"+dir)
}

func TestCPPFrontendCNativeStructRejections(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_native_structs")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	source := cImportOptions(t, dir, filepath.Join(work, "program")).Source
	source.Emit, source.Executable = "cpp", true
	for _, tc := range []struct{ body, want string }{
		// Bit-fields have no address or byte offset in C and C++.
		{`function result(): int64_t { const r: Reading = {tag: 1}; const digest = reading_digest(r); const offset = offsetOf<Reading>(channel); return digest + offset; }`, "bit-field"},
		// Native initializers follow the C declaration order.
		{`function result(): int64_t { const r: Reading = {total: 1, tag: 2}; return reading_digest(r); }`, "declaration order"},
	} {
		source.SourceFile = filepath.Join(work, "invalid.pome")
		input := `import c { Reading, reading_digest } from "telemetry";` + "\n" + tc.body
		if err := os.WriteFile(source.SourceFile, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.body, err, tc.want)
		}
	}
}
