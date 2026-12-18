package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestDiscoveryNativeValueArrays(t *testing.T) {
	x := discoveryIndex{aliases: map[string]discoveryAlias{"defs::Values": {spelling: "std::array<Word, 3>", scope: "defs"}, "defs::Word": {spelling: "long long", scope: "defs"}, "api::Alias": {spelling: "defs::Values", scope: "api"}}}
	types := map[string]kir.Type{"long long": kir.TypeI64, "unsigned char": kir.TypeU8}
	for _, s := range []struct {
		native string
		want   kir.Type
	}{
		{"std::array<long long, 4>", kir.ArrayType(4, kir.TypeI64)},
		{"::std::array<std::array<unsigned char, 3>, 2>", kir.ArrayType(2, kir.ArrayType(3, kir.TypeU8))},
		{"std::array<long long, 0>", kir.ArrayType(0, kir.TypeI64)},
		{"api::Alias", kir.ArrayType(3, kir.TypeI64)},
	} {
		got, ok, err := x.arrayValueType(s.native, "api", types, "values.hpp", 0)
		if err != nil || !ok || got != s.want {
			t.Fatal(s.native, got, err)
		}
	}
	for _, s := range []string{"std::array<long long, -1>", "std::array<long long, 4097>", "std::array<long long, 01>", "std::array<long long>", "std::array<long long, 2, 3>", "std::array<long long, 2> trailing", "std::array<const long long, 2>", "std::array<std::array<long long, 65>, 64>", strings.Repeat("std::array<", 9) + "long long" + strings.Repeat(", 1>", 9)} {
		if _, _, err := x.arrayValueType(s, "api", types, "values.hpp", 0); err == nil {
			t.Fatal("invalid array accepted", s)
		}
	}
}

func TestDiscoveryVolatileQualifierNames(t *testing.T) {
	for _, name := range []string{"volatile_tag", "api::nonvolatile", "const api::volatile_record&"} {
		if discoveryVolatileQualifier(name) {
			t.Fatal("identifier treated as qualifier", name)
		}
	}
	for _, name := range []string{"volatile long long &", "const volatile Word&&", "std::array<volatile Word, 2>"} {
		if !discoveryVolatileQualifier(name) {
			t.Fatal("volatile qualifier lost", name)
		}
	}
}
