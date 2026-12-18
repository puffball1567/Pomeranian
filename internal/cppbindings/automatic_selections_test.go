package cppbindings

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestReviewedHeaderSelections(t *testing.T) {
	dir := t.TempDir()
	header := discoveryNestedFixture + `
namespace review {
enum class Status : std::uint8_t { Ready = 7 };
inline std::uint16_t choose(std::uint16_t value) noexcept { return value; }
inline std::uint64_t choose(std::uint64_t value) noexcept { return value; }
}
`
	if err := os.WriteFile(filepath.Join(dir, "review.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	h := AutomaticHeader{
		Name: "review", Header: "review.hpp", Namespace: "review",
		TrustReason: "Reviewed scalar and enum declarations in review.",
		Selections: []DiscoverySelection{
			nestedDiscoverySelection("Read", "exported::Item::read"),
			{Name: "Choose", Symbol: "review::choose", TrustReason: "Reviewed by-value uint16 overload.",
				Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeU16}, Result: kir.TypeU16}},
			{Name: "Ready", Symbol: "review::Status::Ready", Kind: "enum-member", TrustReason: "Reviewed scoped enumerator."},
			{Name: "Unused", Symbol: "absent", TrustReason: "An unrequested declaration is never looked up."},
		},
	}
	requests := []ImportRequest{{"review", "Read"}, {"review", "Choose"}, {"review", "Ready"}, {"review", "Status"}, {"review", "Read"}}
	opts := DiscoveryOptions{IncludeDirs: []string{dir}}
	got, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{h}, requests, opts)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Discover(context.Background(), DiscoveryPlan{
		Version: 1, Library: h.Name, Header: h.Header, Functions: h.Selections[:3],
	}, opts)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.libraries, want.libraries) {
		t.Fatalf("project selections differ from the discovery plan: %+v / %+v", got.libraries, want.libraries)
	}
	enum := got.enumTypes["review"]["Status"]
	if enum.typ != kir.NativeEnumType("review.hpp", "review::Status", kir.TypeU8) || !reflect.DeepEqual(enum.members, []string{"Ready"}) {
		t.Fatalf("automatic enum alongside reviewed selections: %+v", enum)
	}

	h.Selections[0].NoEscape = false
	if catalog, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{h}, requests[:1], opts); catalog != nil || err == nil || !strings.Contains(err.Error(), "explicit noEscape promise") {
		t.Fatalf("missing per-selection noEscape returned %v (%v)", catalog, err)
	}
}

func TestReviewedHeaderSelectionBoundaries(t *testing.T) {
	h := AutomaticHeader{
		Name: "matrix", Header: "unused.hpp", Selections: []DiscoverySelection{
			{Name: "Change", Symbol: "unused::change", TrustReason: "Reviewed native change operation."},
		},
	}
	explicit, err := decodeDoc(t, sample())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	opts := DiscoveryOptions{Clang: "unavailable-clang"}
	got, err := WithAutomatic(ctx, explicit, []AutomaticHeader{h}, []ImportRequest{{"matrix", "Change"}}, opts)
	if err != nil || !reflect.DeepEqual(got.libraries, explicit.libraries) {
		t.Fatalf("explicit catalog precedence: %v", err)
	}
	if got, err := WithAutomatic(ctx, nil, []AutomaticHeader{h}, []ImportRequest{{"matrix", "Other"}}, opts); got != nil || err == nil || !strings.Contains(err.Error(), "not a reviewed selection") {
		t.Fatalf("unreviewed name returned %v (%v)", got, err)
	}
	h.Selections = append(h.Selections, h.Selections[0])
	if err := ValidateAutomaticHeaders([]AutomaticHeader{h}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate reviewed names: %v", err)
	}
	h.Selections = h.Selections[:1]
	h.TrustReason = "Reviewed scalar fallback."
	h.Selections[0].TrustReason = ""
	if err := ValidateAutomaticHeaders([]AutomaticHeader{h}); err == nil || !strings.Contains(err.Error(), "trust") {
		t.Fatalf("header-wide review accepted in place of a per-selection review: %v", err)
	}
}
