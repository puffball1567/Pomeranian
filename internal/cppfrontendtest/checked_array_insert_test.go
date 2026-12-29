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
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendCheckedArrayInsert(t *testing.T) {
	checkArrayEditFixture(t, "checked_array_insert", "dynamic-insert", 1218, "70 80 91 92 0 1 70 80 91 92 42\n")
}

func TestCPPFrontendCheckedArrayInsertAll(t *testing.T) {
	checkArrayEditFixture(t, "checked_array_insert_all", "dynamic-insert-all", 1215, "70 80 90 0 1 70 80 90 42\n")
}

func checkArrayEditFixture(t *testing.T, fixture, operation string, fields int, suffix string) {
	t.Helper()
	source, err := os.ReadFile("testdata/" + fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	var bindings []outBinding
	for _, binding := range optionalKnownBindings() {
		if binding.Name == "Traceuint64" || binding.Name == "Tracestring" {
			bindings = append(bindings, binding)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{CPPBindings: writeOutCatalog(t, bindings)})
	data, _, err := kir.Encode(module)
	if err != nil || !strings.Contains(string(data), `"op": "`+operation+`"`) {
		t.Fatalf("missing checked array edit in KIR: %v", err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	oracle := "testdata/" + fixture + "_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != fields || !strings.HasSuffix(string(want), suffix) {
		t.Fatalf("handwritten C++ reference failed: %v (%d fields)", err, len(strings.Fields(string(want))))
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendCheckedArrayInsertRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`values.insertAt(0)`, "1..64 items"},
		{`values.insertAt(false, 0)`, "index must be a fixed-width integer"},
		{`values.insertAt(0, "text")`, "item type must match"},
		{`fixed.insertAt(0, 1)`, "requires an Array<T>"},
		{`arrayInsertAt(owners, 0, box(1))`, "copyable value elements"},
		{`arrayInsertAt<int64>(values, 0, 1)`, "without type arguments"},
		{`values.insertAt?.(0, 1)`, "optional source call requires a callable target"},
		{`values.insertAt(0` + strings.Repeat(",1", 65) + `)`, "1..64 items"},
		{`values.insertAllAt(0)`, "one array segment"},
		{`values.insertAllAt(0, fixed, fixed)`, "one array segment"},
		{`values.insertAllAt(0, 42)`, "segment must be an array of the same element type"},
		{`values.insertAllAt(0, flags)`, "element"},
		{`values.insertAllAt(false, fixed)`, "index must be a fixed-width integer"},
		{`fixed.insertAllAt(0, fixed)`, "requires an Array<T>"},
		{`arrayInsertAllAt<int64>(values, 0, fixed)`, "without type arguments"},
	} {
		t.Run(tc.diagnostic+"/"+tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{const values:Array<int64>=[42];const fixed:[1]int64=[42];const owners:Array<Box<int64>>=[box(42)];const flags:boolean[1]=[true];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid insertion accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
