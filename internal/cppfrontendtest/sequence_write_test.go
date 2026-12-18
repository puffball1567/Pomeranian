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

func TestCPPFrontendSequenceWrite(t *testing.T) {
	source, err := os.ReadFile("testdata/sequence_write.kirsrc")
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
	oracle := "testdata/sequence_write_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 6222 ||
		!strings.HasSuffix(string(want), "0 0 0 h 1 2 3 1 h41ffff 1 2 3 1 2 3 1 hff00ff 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v", err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}

func TestCPPFrontendSequenceWriteRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`values.with(0)`, "sequence write requires an index and replacement"},
		{`values.with(0, 42, 0)`, "sequence write requires an index and replacement"},
		{`values.with(false, 42)`, "sequence index must be"},
		{`values.with(0, "x")`, "sequence replacement must match"},
		{`"ab".with(0, 256)`, "literal"},
		{`"ab".write(0, uint16(1))`, "sequence replacement must match"},
		{`"ab".write(0)`, "sequence write requires an index and replacement"},
		{`values.with<int64>(0, 1)`, "do not accept explicit type arguments"},
		{`values.with?.(0, 1)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{const values:Array<int64>=[42];`
			data, diag, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid update accepted or misdiagnosed: %v %s %s", err, diag, data)
			}
		})
	}
}

func TestCPPFrontendSequenceWriteFreestanding(t *testing.T) {
	source := `function result():int64{
const xs:[3]int64=[8,14,20];
const edited=xs.with(-1,42);
return edited.ok?edited.value[2]:0;
}`
	options := sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 3, FreestandingMaxRecordFields: 4}
	data, err := generateCPPImport(t, source, options)
	if err != nil || len(data) == 0 {
		t.Fatalf("freestanding relative update failed: %v", err)
	}
	options.FreestandingMaxRecordFields = 3
	data, err = generateCPPImport(t, source, options)
	if err == nil || len(data) != 0 {
		t.Fatal("relative update bypassed the checked result's record budget")
	}
}
