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

func TestCPPFrontendComputedValueNoexceptDiscovery(t *testing.T) {
	fixture, err := filepath.Abs(filepath.Join("testdata", "computed_value_noexcept"))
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
	discovery := cppbindings.DiscoveryOptions{IncludeDirs: []string{fixture}, Defines: []string{"POME_VALUES_NOTHROW=1"}}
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

	for _, selection := range plan.Functions {
		t.Run("throwing "+selection.Name, func(t *testing.T) {
			negativePlan := plan
			negativePlan.Functions = []cppbindings.DiscoverySelection{selection}
			negativeOptions := discovery
			negativeOptions.Defines = []string{"POME_VALUES_NOTHROW=0"}
			out, err := cppbindings.Discover(ctx, negativePlan, negativeOptions)
			if err == nil || len(out) != 0 {
				t.Fatalf("expected Clang to reject the throwing %s: %v", selection.Symbol, err)
			}
			want := "noexcept"
			switch selection.Name {
			case "Length", "Size", "Tag":
				want = "native overload must be noexcept without changing the selected declaration"
			}
			if !strings.Contains(err.Error(), "Clang binding signature validation failed") || !strings.Contains(err.Error(), want) {
				t.Fatalf("unexpected diagnostic for %s: %v", selection.Symbol, err)
			}
		})
	}
}
