package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendComputedConstructorNoexceptDiscovery(t *testing.T) {
	dir := filepath.Join("testdata", "computed_constructor_noexcept")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"std::is_nothrow_constructible_v<computed_constructors::Value, const std::int32_t&>",
		"std::is_nothrow_constructible_v<computed_constructors::Derived, std::uint16_t&>",
		"std::is_nothrow_constructible_v<computed_constructors::Derived, std::uint64_t&>",
	} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "90\n28\n137\n3\n0\n3\n" {
		t.Fatalf("reference output: %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"},
		"-I"+dir, "-DPOME_CTOR_NOTHROW=1", "-DPOME_MEMBER_NOTHROW=1")

	header := source.CPPHeaders[0]
	narrow := header.Selections[1]
	wide := header.Selections[2]
	direct := narrow
	direct.Symbol = "computed_constructors::Value::Value"
	for _, tc := range []struct {
		name, define string
		selection    cppbindings.DiscoverySelection
		accept       bool
	}{
		{"wide alongside throwing narrow", "POME_CTOR_NOTHROW=0", wide, true},
		{"direct narrow overload throws", "POME_CTOR_NOTHROW=0", direct, false},
		{"inherited narrow overload throws", "POME_CTOR_NOTHROW=0", narrow, false},
		{"derived member default construction throws", "POME_MEMBER_NOTHROW=0", wide, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := cppbindings.DiscoveryPlan{Version: 1, Library: header.Name, Header: header.Header,
				Functions: []cppbindings.DiscoverySelection{tc.selection}}
			options := cppbindings.DiscoveryOptions{IncludeDirs: []string{dir}, Defines: []string{tc.define}}
			data, err := cppbindings.Discover(ctx, plan, options)
			if tc.accept {
				if err != nil || len(data) == 0 {
					t.Fatalf("nonthrowing overload rejected: %v", err)
				}
				return
			}
			if err == nil || len(data) != 0 || !strings.Contains(err.Error(), "native constructor must be accessible and nonthrowing") {
				t.Fatalf("expected Clang to reject the configured constructor: %q (%v)", data, err)
			}
		})
	}
}
