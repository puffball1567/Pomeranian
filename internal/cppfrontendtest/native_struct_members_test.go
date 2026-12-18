package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructMembers(t *testing.T) {
	fixture := filepath.Join("testdata", "native_struct_members")
	raw, diagnostics, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(fixture, "main.pome"))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostics)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(cpp), "\nstruct kir_native_struct_"); count != 3 {
		t.Fatalf("expected one definition for each of three native structs, got %d", count)
	}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("native struct member operations must require Koichiro")
	}

	ref := filepath.Join(fixture, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, ref)
	binary := filepath.Join(t.TempDir(), "reference")
	if diagnostics, err := exec.Command("clang++", "-std=c++20", "-O2", ref, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, diagnostics)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || string(want) == "0\n" {
		t.Fatalf("reference produced %q: %v", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructMemberRejections(t *testing.T) {
	const declarations = `
type Header = struct { value: uint64; };
type Other = struct { value: uint64; };
type Frame = struct { header: Header; };
`
	var deep strings.Builder
	deep.WriteString("type Layer0 = struct { value: uint64; };\n")
	for level := 1; level <= 32; level++ {
		fmt.Fprintf(&deep, "type Layer%d = struct { inner: Layer%d; };\n", level, level-1)
	}
	deep.WriteString("function result(): uint64 { return 0; }")
	frontend := buildFrontend(t)
	for _, item := range []struct{ name, source, want string }{
		{"const root", declarations + `function result(): uint64 { const f: Frame = {}; f.header.value = 1; return f.header.value; }`, "mutable"},
		{"distinct nested type", declarations + `function result(): uint64 { let f: Frame = {}; const x: Other = {}; f.header = x; return f.header.value; }`, "assignment type mismatch"},
		{"unknown nested member", declarations + `function result(): uint64 { let f: Frame = {}; f.header.missing = 1; return 0; }`, "unknown native struct member"},
		{"missing layout member", declarations + `function result(): int64 { return offsetOf<Frame>(header.missing); }`, "unknown native struct member"},
		{"write through scalar", declarations + `function result(): uint64 { let f: Frame = {}; f.header.value.missing = 1; return 0; }`, "named member path"},
		{"recursive storage", `type A = struct { b: B; }; type B = struct { a: A; }; function result(): uint64 { return 0; }`, "cyclic"},
		{"managed member", `type Header = struct { items: Array<uint64>; }; function result(): uint64 { return 0; }`, "native struct members must"},
		{"oversized type descriptor", deep.String(), "native struct type exceeds 64 KiB"},
	} {
		t.Run(item.name, func(t *testing.T) {
			raw, diagnostics, err := invoke(t, frontend, item.source)
			if err == nil || len(raw) != 0 || !strings.Contains(diagnostics, item.want) {
				t.Fatalf("expected rejection containing %q: %v\n%s", item.want, err, diagnostics)
			}
		})
	}
}
