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
)

func TestCPPFrontendNativeEnumAggregates(t *testing.T) {
	dir := filepath.Join("testdata", "native_enum_aggregates")
	options := sourcecompiler.Options{
		Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome"),
		KoichiroIncludeDirs: []string{dir},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, options, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range []string{"native_fixture::Mode current;", "native_fixture::Mode history[2][3];", "native_fixture::Mode mode;"} {
		if !strings.Contains(string(cpp), declaration) {
			t.Fatalf("expected C++ declaration %q", declaration)
		}
	}

	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	var expected string
	for _, optimization := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror",
			optimization, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("C++ reference build at %s: %v\n%s", optimization, err, out)
		}
		out, err := exec.CommandContext(ctx, binary).Output()
		if lines := strings.Fields(string(out)); err != nil || len(lines) != 14 || lines[13] != "42" {
			t.Fatalf("unexpected C++ reference result at %s: %q (%v)", optimization, out, err)
		}
		if expected != "" && expected != string(out) {
			t.Fatalf("C++ reference disagrees between optimization levels: %q vs %q", expected, out)
		}
		expected = string(out)
	}
	checkMapNativeModes(t, cpp, "", expected, []string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}

const nativeEnumAggregateDeclarations = `
type Mode = CppEnum<"modes.hpp", "native_fixture::Mode", uint16>;
type Other = CppEnum<"modes.hpp", "native_fixture::Other", uint16>;
type Packet = struct { current: Mode; history: Mode[2] };
type Status = union { mode: Mode; sequence: uint64 };
`

func TestCPPFrontendNativeEnumAggregateRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ name, statements, want string }{
		{"integer field", "const p: Packet = { current: uint16(1) }; return 0;", "initializer type mismatch"},
		{"different enum field", "let p: Packet = {}; p.current = enumFromValue<Other>(uint16(5)); return 0;", "assignment type mismatch"},
		{"different enum array initializer", "const p: Packet = { history: [enumFromValue<Other>(uint16(5))] }; return 0;", "initializer element type mismatch"},
		{"different enum array write", "let p: Packet = {}; p.history[0] = enumFromValue<Other>(uint16(5)); return 0;", "assignment type mismatch"},
		{"invalid index", "const p: Packet = {}; return int64(enumValue(p.history[2]));", "index out of bounds"},
		{"integer union member", "let u: Status = {}; u.mode = uint16(1); return 0;", "assignment type mismatch"},
		{"inactive enum member", "const u: Status = {sequence: 17}; return int64(enumValue(u.mode));", "not proven active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := nativeEnumAggregateDeclarations + "function result(): int64 {" + tc.statements + "}"
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: frontend, Emit: "kir", Koichiro: os.Getenv("KIR_KOICHIRO"),
			}, strings.NewReader(source))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q: %v", tc.want, err)
			}
		})
	}
}

func TestCPPFrontendNativeEnumAlignmentDependency(t *testing.T) {
	options := sourcecompiler.Options{
		Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true,
		KoichiroIncludeDirs: []string{filepath.Join("testdata", "native_enum_aggregates")},
	}
	// The enum occurs only inside a transitive alignas dependency.
	const source = nativeEnumAggregateDeclarations + `
type First = struct alignas(alignOf<Mode[2]>()) { flag: uint8; };
type Second = union alignas(alignOf<First>()) { flag: uint8; };
function result(): int64 { return alignOf<Second>(); }
`
	cpp, err := sourcecompiler.GenerateChecked(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`#include "modes.hpp"`, "alignof(std::array<native_fixture::Mode, 2>)",
		"std::underlying_type_t<native_fixture::Mode>"} {
		if !strings.Contains(string(cpp), expected) {
			t.Fatalf("missing alignment dependency %q", expected)
		}
	}
	options.Freestanding = true
	options.Executable = false
	if out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source)); err == nil ||
		len(out) != 0 || !strings.Contains(err.Error(), "freestanding source requires nonallocating executable core") {
		t.Fatalf("expected hosted-only alignment dependency: %v", err)
	}
}
