package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendMapSelection(t *testing.T) {
	source, err := os.ReadFile("testdata/map_selection.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	var bindings []outBinding
	for _, binding := range optionalKnownBindings() {
		if binding.Name == "Traceuint64" {
			bindings = append(bindings, binding)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{CPPBindings: writeOutCatalog(t, bindings)})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	oracle := "testdata/map_selection_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 5596 || !strings.HasSuffix(string(want), "42 7 20 10 0 1 2 42 1 2 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v", err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendMapSelectionRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`table.pick()`, "Map selection requires a Map and one key array"},
		{`table.omit(keys, keys)`, "Map selection requires a Map and one key array"},
		{`table.pick(1)`, "array of exactly the Map key type"},
		{`table.omit(other)`, "array of exactly the Map key type"},
		{`table.pick(texts)`, "array of exactly the Map key type"},
		{`mapPick(keys, keys)`, "Map selection requires Map<K,V>"},
		{`mapOmit<uint8>(table, keys)`, "without type arguments"},
		{`table.pick<uint8>(keys)`, "do not accept explicit type arguments"},
		{`table.omit?.(keys)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{
const table = new Map<uint8,int64>();
const keys:[2]uint8=[0,255];
const other:[0]uint64=[];
const texts:Array<string>=[];`
			data, diag, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid selection accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}
