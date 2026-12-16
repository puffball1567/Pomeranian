package kir

import "testing"

func TestCPPFixedIntegerCasts(t *testing.T) {
	widths := []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64}
	for _, source := range widths {
		for _, target := range widths {
			got := cppCoerce(target, source, "get()")
			want := "static_cast<" + cppType(target) + ">(get())"
			if source == target {
				want = "get()"
			}
			if got != want {
				t.Errorf("%v to %v: got %s, want %s", source, target, got, want)
			}
		}
	}
}

func TestCPPIntegerCastBoundaries(t *testing.T) {
	for _, tc := range []struct {
		target, source Type
		want           string
	}{
		{TypeU32, TypeConstInt, "static_cast<std::uint32_t>(x)"},
		{TypeU64, TypeConstInt, "kir_cast<std::uint64_t>(x)"},
		{TypeF64, TypeI32, "kir_float_cast<double>(x)"},
		{ParameterType("T"), TypeU32, "kir_numeric_cast<T>(x)"},
		{TypeI16, ParameterType("T"), "kir_cast<std::int16_t>(x)"},
	} {
		if got := cppCoerce(tc.target, tc.source, "x"); got != tc.want {
			t.Errorf("%v to %v: got %s, want %s", tc.source, tc.target, got, tc.want)
		}
	}
	if got := cppContractRead("x", TypeI32, true); got != "kir_cast<std::int32_t>(x)" {
		t.Fatalf("lost fresh read for a modified contract parameter: %s", got)
	}
}
