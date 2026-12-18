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

func TestCPPFrontendMapEdit(t *testing.T) {
	source, err := os.ReadFile("testdata/map_edit.kirsrc")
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
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}

	const oracle = "testdata/map_edit_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 4663 ||
		!strings.HasSuffix(string(want), "70 80 1 42 70 80 70 70 0 0 0 0 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v (%d output fields)", err, len(strings.Fields(string(want))))
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendMapEditRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`table.take()`, "Map operation argument count mismatch"},
		{`table.take(0, 42)`, "Map operation argument count mismatch"},
		{`table.take(int64(1))`, "Map key type mismatch"},
		{`table.take(256)`, "literal"},
		{`table.clear(1)`, "Map operation argument count mismatch"},
		{`mapClear(1)`, "Map operation requires Map<K,V>"},
		{`mapTake<uint8>(table, 1)`, "does not accept explicit type arguments"},
		{`table.clear<uint8>()`, "do not accept explicit type arguments"},
		{`table.take?.(0)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{const table=new Map<uint8,int64>();`
			data, diag, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid Map edit accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}
