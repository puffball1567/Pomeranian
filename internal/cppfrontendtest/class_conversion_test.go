package cppfrontendtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendClassConversions(t *testing.T) {
	checkScalarParity(t, "class_conversions")
}

func TestCPPFrontendClassBooleanContexts(t *testing.T) {
	const program = `class Counter {
  value: int32_t
  operator as(): boolean { return this.value > 0; }
}
function result(): int64_t {
  let count: int32_t = 3;
  let sum: int64_t = 0;
  for (; new Counter(count); count--) { sum += 1; }
  do { count++; } while (new Counter(3 - count));
  if (const limit = new Counter(count)) { sum += int64_t(limit.value); }
  return new Counter(count) ? sum : -1;
}`
	m := standardTextModule(t, map[string]string{"main.pome": program}, "main.pome", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "6\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendClassConversionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	const convert = "operator as(): int32_t { return this.raw; }"
	for _, tc := range []struct{ name, methods, use string }{
		{"parameter", "operator as(x: int32_t): int32_t { return x; }", ""},
		{"duplicate", convert + "operator as(): int32 { return this.raw; }", ""},
		{"static", "static operator as(): int32_t { return 1; }", ""},
		{"void", "operator as(): void { }", ""},
		{"string", `operator as(): string { return "x"; }`, ""},
		{"mutating", "operator as(): int32_t { this.raw++; return this.raw; }", ""},
		{"wrong target", convert, "const x = v as uint32_t;"},
		{"implicit assignment", convert, "const x: int32_t = v;"},
		{"implicit addition", convert, "const x = v + 1;"},
		{"missing boolean", convert, "if(v){return 1;}"},
		{"boolean assignment", "operator as(): boolean {return true;}", "const x: boolean = v;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := "class V { raw: int32_t; " + tc.methods + " } function result(): int64_t { const v = new V(1); " + tc.use + " return 0; }"
			if out, diag, err := invoke(t, frontend, program); err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid conversion accepted", diag)
			}
		})
	}
}

func TestCPPFrontendClassConversionCABI(t *testing.T) {
	const source = `class Reading {
  value: int32_t;
  operator as(): int32_t { return this.value * 2; }
  operator as(): boolean { return this.value > 0; }
}
export c function readCode(n: int32_t): int32_t {
  const r = new Reading(n);
  if (r) { return r as int32_t; }
  return 0;
}`
	raw, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatal(diag, err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "reading")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(m)
	if err != nil || strings.Contains(string(header), "Reading") || !strings.Contains(string(header), "readCode") {
		t.Fatal(string(header), err)
	}
	const client = `// @koichiro file
// @spatial file
// @initcheck file
#include "reading.h"
int main(void) { return readCode(21) == 42 && readCode(-1) == 0 ? 0 : 1; }
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"reading.h": header, "client.c": []byte(client), "client.cpp": []byte(client), "library.cpp": artifact.Source} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	checkNativeLibraryClient(t, dir, "", "")
	checkNativeOwnerKoichiroFlags(t, []string{"-x", "c", "-std=c11"}, filepath.Join(dir, "client.c"))
	object := buildCFixture(t, dir, filepath.Join(dir, "client.c"))
	checkNativeModesWithObjects(t, artifact.Source, "", "", nil, []string{"O2", "gcc", "asan", "lsan", "valgrind"}, []string{object})
}
