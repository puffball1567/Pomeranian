package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendComputedConversionNoexceptDiscovery(t *testing.T) {
	fixture, err := filepath.Abs(filepath.Join("testdata", "computed_conversion_noexcept"))
	if err != nil {
		t.Fatal(err)
	}
	selections, err := os.Open(filepath.Join(fixture, "selections.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer selections.Close()
	plan, err := cppbindings.DecodeDiscoveryPlan(selections)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	discovery := cppbindings.DiscoveryOptions{IncludeDirs: []string{fixture}, Defines: []string{"POME_CONVERSION_NOTHROW=1"}}
	catalog, err := cppbindings.Discover(ctx, plan, discovery)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, catalog, 0600); err != nil {
		t.Fatal(err)
	}
	generated, err := sourcecompiler.Generate(ctx, sourcecompiler.Options{
		Frontend: buildFrontend(t), CPPBindings: path, Emit: "cpp", Executable: true,
		SourceFile: filepath.Join(fixture, "main.pome"), Koichiro: os.Getenv("KIR_KOICHIRO"),
		KoichiroIncludeDirs: discovery.IncludeDirs, CPPDefines: discovery.Defines,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "42\n" {
		t.Fatalf("unexpected C++ reference result: %q", want)
	}
	checkNativeModes(t, generated, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"},
		"-I"+fixture, "-D"+discovery.Defines[0])

	for _, selection := range plan.Functions[1:] {
		t.Run("throwing "+selection.Name, func(t *testing.T) {
			negative := plan
			negative.Functions = []cppbindings.DiscoverySelection{selection}
			opts := discovery
			opts.Defines = []string{"POME_CONVERSION_NOTHROW=0"}
			checkThrowingConversionDiscovery(t, ctx, negative, opts)
		})
	}
	t.Run("nonthrowing const overload alongside throwing mutable overload", func(t *testing.T) {
		selection := plan.Functions[4]
		signature := *selection.Signature
		signature.Receiver = "mutable"
		selection.Signature = &signature
		plan.Functions = []cppbindings.DiscoverySelection{selection}
		checkThrowingConversionDiscovery(t, ctx, plan, discovery)
	})
}

func checkThrowingConversionDiscovery(t *testing.T, ctx context.Context, plan cppbindings.DiscoveryPlan, options cppbindings.DiscoveryOptions) {
	t.Helper()
	out, err := cppbindings.Discover(ctx, plan, options)
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "Clang binding signature validation failed") || !strings.Contains(err.Error(), "noexcept") {
		t.Fatalf("expected Clang to reject %s: %v", plan.Functions[0].Name, err)
	}
}
