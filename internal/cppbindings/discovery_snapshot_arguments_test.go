package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestDiscoverySnapshotRvalueArguments(t *testing.T) {
	x := discoveryIndex{aliases: map[string]discoveryAlias{"defs::Word": {spelling: "long long", scope: "defs"}, "defs::Values": {spelling: "std::array<Word, 3>", scope: "defs"}, "defs::Frozen": {spelling: "const Values", scope: "defs"}, "api::Take": {spelling: "defs::Values &&", scope: "api"}}}
	types := map[string]kir.Type{"long long": kir.TypeI64, "unsigned char": kir.TypeU8, "float": kir.TypeF32}
	for _, tc := range []struct {
		spelling, mode string
		typ            kir.Type
	}{
		{"long long &&", "rvalue-ref", kir.TypeI64}, {"const long long &&", "const-rvalue-ref", kir.TypeI64}, {"float const &&", "const-rvalue-ref", kir.TypeF32},
		{"defs::Values &&", "rvalue-ref", kir.ArrayType(3, kir.TypeI64)}, {"defs::Frozen &&", "const-rvalue-ref", kir.ArrayType(3, kir.TypeI64)}, {"api::Take", "rvalue-ref", kir.ArrayType(3, kir.TypeI64)},
		{"const std::array<std::array<unsigned char, 3>, 2> &&", "const-rvalue-ref", kir.ArrayType(2, kir.ArrayType(3, kir.TypeU8))}, {"std::array<long long, 0> &&", "rvalue-ref", kir.ArrayType(0, kir.TypeI64)},
	} {
		typ, mode, err := x.valueType(tc.spelling, "api", types, true, "api.hpp")
		if err != nil || typ != tc.typ || mode != tc.mode {
			t.Fatal(tc.spelling, typ, mode, err)
		}
	}
	for _, spelling := range []string{"volatile long long &&", "const volatile defs::Values &&", "std::array<long long, 4097> &&", "std::array<std::array<long long, 65>, 64> &&", "std::array<long long &, 0> &&", "std::array<std::string, 0> &&", "long long *&&", "void &&", strings.Repeat("std::array<", 9) + "long long" + strings.Repeat(", 1>", 9) + " &&"} {
		if _, _, err := x.valueType(spelling, "api", types, true, "api.hpp"); err == nil {
			t.Fatal("unsupported rvalue accepted", spelling)
		}
	}
	for _, spelling := range []string{"long long &&", "defs::Values &&"} {
		if _, _, err := x.valueType(spelling, "api", types, false, "api.hpp"); err == nil {
			t.Fatal("unselected reference result accepted")
		}
	}
}
