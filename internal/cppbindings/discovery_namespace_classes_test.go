package cppbindings

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoveryNamespaceAliasClassOwners(t *testing.T) {
	dir := t.TempDir()
	header := discoveryNestedFixture + `
namespace target {
struct Counter {static std::uint64_t value() noexcept {return 11;}};
inline namespace rev {
struct Counter {static std::uint64_t value() noexcept {return 42;}};
}
}
namespace public_api = ::exported;
namespace short_vault = ::implementation;
namespace published {inline namespace v2 {namespace vault = ::short_vault;}}
namespace selected_revision = ::target::rev;
namespace implementation {
inline std::uint64_t reopened() noexcept {return 19;}
extern "C++" {struct Bridge {static bool active() noexcept {return true;}};}
}
`
	if err := os.WriteFile(filepath.Join(dir, "classes.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	plan := DiscoveryPlan{Version: 1, Library: "classes", Header: "classes.hpp", Functions: []DiscoverySelection{
		nestedDiscoverySelection("Create", "public_api::Item::Item"),
		nestedDiscoverySelection("Read", "published::vault::Vault::Public::read"),
		nestedDiscoverySelection("Make", "short_vault::Vault::Entry::make"),
		nestedDiscoverySelection("TokenRead", "public_api::Kit::Entry::Token::read"),
		{Name: "CounterValue", Symbol: "selected_revision::Counter::value", TrustReason: "Reviewed static scalar operation."},
		{Kind: "enum-member", Name: "Ready", Symbol: "public_api::Item::State::Ready", TrustReason: "Reviewed public scoped enum."},
		{Name: "Reopened", Symbol: "implementation::reopened", TrustReason: "Reviewed scalar operation in a reopened namespace."},
		{Name: "Linked", Symbol: "short_vault::Bridge::active", TrustReason: "Reviewed scalar operation in a linkage block."},
	}}
	opts := DiscoveryOptions{IncludeDirs: []string{dir}}
	raw, err := Discover(context.Background(), plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	canonical := []string{"implementation::Vault::Entry::Entry", "implementation::Vault::Entry::read",
		"implementation::Vault::Entry::make", "implementation::Vault::Entry::Token::read",
		"target::rev::Counter::value", "implementation::Vault::Entry::State::Ready",
		"implementation::reopened", "implementation::Bridge::active"}
	for i, symbol := range canonical {
		plan.Functions[i].Symbol = symbol
	}
	direct, err := Discover(context.Background(), plan, opts)
	if err != nil || !bytes.Equal(raw, direct) {
		t.Fatalf("canonical and namespace-alias selections differ: %v\n%s\n%s", err, raw, direct)
	}

	header += `
namespace unrelated::implementation {
struct Vault {struct Entry {bool read() const noexcept {return false;}};};
}
`
	if err := os.WriteFile(filepath.Join(dir, "classes.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	plan.Functions[0].Symbol = "public_api::Item::Item"
	plan.Functions[4].Symbol = "selected_revision::Counter::value"
	mixed, err := Discover(context.Background(), plan, opts)
	if err != nil || !bytes.Equal(raw, mixed) {
		t.Fatalf("an unrelated same-named namespace affected the selected declaration tree: %v\n%s", err, mixed)
	}

	for _, symbol := range []string{
		"short_vault::Vault::Secret::read",
		"public_api::HiddenView::Hidden",
		"published::vault::Vault::Public::hidden",
	} {
		t.Run(symbol, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Selected", symbol)}
			raw, err := Discover(context.Background(), plan, opts)
			if len(raw) != 0 || err == nil || !strings.Contains(err.Error(), "private") && !strings.Contains(err.Error(), "not public") {
				t.Fatalf("inaccessible selection returned a catalog or the wrong diagnostic: %s (%v)", raw, err)
			}
		})
	}
}
