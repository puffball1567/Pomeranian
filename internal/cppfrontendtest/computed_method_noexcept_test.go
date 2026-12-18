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

func TestCPPFrontendComputedMethodNoexceptDiscovery(t *testing.T) {
	fixture, err := filepath.Abs(filepath.Join("testdata", "computed_method_noexcept"))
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
	discovery := cppbindings.DiscoveryOptions{IncludeDirs: []string{fixture}, Defines: []string{"POME_METHOD_NOTHROW=1"}}
	catalog, err := cppbindings.Discover(ctx, plan, discovery)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, catalog, 0600); err != nil {
		t.Fatal(err)
	}
	opts := sourcecompiler.Options{
		Frontend: buildFrontend(t), CPPBindings: path, Emit: "cpp", Executable: true,
		SourceFile: filepath.Join(fixture, "main.pome"), Koichiro: os.Getenv("KIR_KOICHIRO"),
		KoichiroIncludeDirs: discovery.IncludeDirs, CPPDefines: discovery.Defines,
	}
	generated, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "42\n" {
		t.Fatalf("unexpected C++ reference result: %q", want)
	}
	checkNativeModes(t, generated, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"},
		"-I"+fixture, "-D"+discovery.Defines[0])

	for _, test := range []struct {
		name, define string
		selection    cppbindings.DiscoverySelection
	}{
		{"const receiver becomes throwing", "POME_METHOD_NOTHROW=0", plan.Functions[2]},
		{"static member becomes throwing", "POME_METHOD_NOTHROW=0", plan.Functions[5]},
		{"only the other overload is nonthrowing", "POME_METHOD_NOTHROW=1", cppbindings.DiscoverySelection{
			Name: "Split", Symbol: "computed_members::Counter::split", NoEscape: true,
			Signature:   plan.Functions[3].Signature,
			TrustReason: "Copies the receiver value.",
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan.Functions = []cppbindings.DiscoverySelection{test.selection}
			discovery.Defines = []string{test.define}
			out, err := cppbindings.Discover(ctx, plan, discovery)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "Clang binding signature validation failed") || !strings.Contains(err.Error(), "noexcept") {
				t.Fatalf("expected Clang to reject the potentially throwing native declaration: %v", err)
			}
		})
	}
}
