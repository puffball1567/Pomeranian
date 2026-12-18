package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendAutomaticScalarImports(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"pomeranian.json": `{"version":1,"entry":"main.pome","includeDirs":["."],
			"cppDefines":["POME_TEST_OFFSET=2"],"cppHeaders":[
			{"name":"fixture","header":"api.hpp","namespace":"vendor::inner","trustReason":"Reviewed test functions taking scalars by value."}]}`,
		"main.pome": `import { total } from "./module.pome"
function result(): int64 { return total(20, 20); }`,
		"module.pome": `import cpp { sum as add, enabled, observe } from "fixture";
import cpp { sum } from "fixture";
export function total(a:int64, b:int64): int64 {
  observe(a);
  if (enabled(false)) { return sum(a, 0); }
  return add(a, b);
}`,
		"api.hpp": `#pragma once
#include <cstdint>
namespace vendor::inner {
inline std::int64_t sum(std::int64_t a, std::int64_t b) noexcept { return a + b + POME_TEST_OFFSET; }
inline bool enabled(bool value) noexcept { return value; }
inline void observe(std::int64_t) noexcept {}
inline std::int64_t borrow(const std::int64_t& value) noexcept { return value; }
inline std::int64_t overloaded(std::int64_t value) noexcept { return value; }
inline std::uint64_t overloaded(std::uint64_t value) noexcept { return value; }
inline std::int64_t throwing() { return 1; }
}
`,
		"reference.cpp": `// @koichiro file
// @spatial file
// @initcheck file
#include "api.hpp"
#include <iostream>
int main() {
  vendor::inner::observe(20);
  std::cout << (vendor::inner::enabled(false) ? vendor::inner::sum(20, 0) : vendor::inner::sum(20, 20)) << '\n';
}
`,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(dir, "pomeranian.json")
	output := filepath.Join(dir, "program")
	args := []string{"-project", project, "-frontend", buildFrontend(t), "-koichiro", os.Getenv("KIR_KOICHIRO")}
	opts, err := buildcli.Parse("build", append(args, "-o", output), os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	report, err := sourcecompiler.Dependencies(ctx, opts.Native.Source)
	if err != nil || len(report.NativeHeaders) != 1 || report.NativeHeaders[0] != "api.hpp" || len(report.Sources) != 2 {
		t.Fatalf("unexpected dependencies: %+v, %v", report, err)
	}
	if err := nativebuild.Build(ctx, opts.Native, os.Stderr); err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(dir, "reference.cpp")
	wantBin := filepath.Join(dir, "reference")
	flags := []string{"-DPOME_TEST_OFFSET=2", "-I" + dir}
	checkNativeOwnerKoichiroFlags(t, flags, reference)
	compile := append([]string{"-std=c++20", reference, "-o", wantBin}, flags...)
	if diagnostics, err := exec.Command("clang++", compile...).CombinedOutput(); err != nil {
		t.Fatalf("compile reference: %v\n%s", err, diagnostics)
	}
	want, err := exec.Command(wantBin).Output()
	if err != nil || string(want) != "42\n" {
		t.Fatalf("reference returned %q, %v", want, err)
	}
	got, err := exec.Command(output).Output()
	if err != nil || string(got) != string(want) {
		t.Fatalf("got %q, want %q: %v", got, want, err)
	}
	source := opts.Native.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, generated, "", string(want), []string{"asan", "valgrind"}, flags...)

	for _, c := range []struct{ name, message string }{
		{"borrow", "by-value scalar parameters"},
		{"overloaded", "overloaded declaration requires an explicit signature"},
		{"throwing", "nonthrowing exception specification"},
		{"absent", "native declaration not found"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(dir, c.name+".pome")
			if err := os.WriteFile(path, []byte(`import cpp { `+c.name+` } from "fixture"; function result(): int64 { return 0; }`), 0600); err != nil {
				t.Fatal(err)
			}
			options := opts.Native.Source
			options.SourceFile = path
			options.Emit = "cpp"
			if _, err := sourcecompiler.Generate(ctx, options, nil); err == nil || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("wanted %q, got %v", c.message, err)
			}
		})
	}
}
