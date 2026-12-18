package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryNativeStringArguments(t *testing.T) {
	x := discoveryIndex{probes: map[string]string{"string": "std::basic_string<char>", "string_view": "std::basic_string_view<char>"}, aliases: map[string]discoveryAlias{
		"std::string": {spelling: "std::basic_string<char>"}, "std::string_view": {spelling: "std::basic_string_view<char>"},
		"api::Text": {spelling: "std::string", scope: "api"}, "api::Frozen": {spelling: "const Text", scope: "api"}, "api::Take": {spelling: "Text &&", scope: "api"}, "api::View": {spelling: "std::string_view", scope: "api"},
	}}
	for _, tc := range []struct{ spelling, mode string }{
		{"std::string", "string-value"}, {"const std::string &", "string-const-ref"}, {"std::string &&", "string-rvalue-ref"}, {"const std::string &&", "string-const-rvalue-ref"}, {"Text &&", "string-rvalue-ref"}, {"Frozen &&", "string-const-rvalue-ref"}, {"Take", "string-rvalue-ref"}, {"std::string const &&", "string-const-rvalue-ref"},
		{"std::string_view", "string-view"}, {"std::string_view &&", "string-view-rvalue-ref"}, {"const View &&", "string-view-const-rvalue-ref"}, {"const View &", "string-view-const-ref"}, {"View const &", "string-view-const-ref"},
	} {
		t.Run(tc.spelling, func(t *testing.T) {
			typ, mode, err := x.valueType(tc.spelling, "api", map[string]kir.Type{}, true, "text.hpp")
			if err != nil || typ != kir.TypeString || mode != tc.mode {
				t.Fatalf("%s / %s: %v", typ, mode, err)
			}
		})
	}
	for _, spelling := range []string{"std::string &", "std::string_view &", "volatile std::string &&", "const volatile std::string_view &", "std::string *", "std::wstring &&", "std::basic_string<char,Custom> &&", "std::int64_t &&", "std::array<int,2> &&"} {
		if _, _, err := x.valueType(spelling, "api", map[string]kir.Type{}, true, "text.hpp"); err == nil {
			t.Fatal("unsupported argument accepted", spelling)
		}
	}
	for _, spelling := range []string{"std::string &&", "const View &"} {
		if _, _, err := x.valueType(spelling, "api", nil, false, "text.hpp"); err == nil {
			t.Fatal("reference result inferred without projection", spelling)
		}
	}
}
