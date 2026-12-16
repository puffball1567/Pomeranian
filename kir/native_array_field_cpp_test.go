package kir

import (
	"strings"
	"testing"
)

func TestNativeStructArrayFieldPaths(t *testing.T) {
	matrix := Type(`native-struct:Matrix:[{"name":"samples","type":"array:2:array:3:u32"}]`)
	for _, test := range []struct {
		name     string
		row, col Expression
		want     []string
		absent   []string
	}{
		{
			"constant", effectConstant(1), effectConstant(2),
			[]string{".samples[1LL][2LL]"},
			[]string{"kir_native_field_at_", "kir_native_array_at_"},
		},
		{
			"runtime row", ownedVar("i", TypeU32), effectConstant(1),
			[]string{"kir_native_field_at_2_samples((l0), static_cast<std::uint64_t>(l1))[1LL]", "if (slot < 2) { return parent.samples[slot]; }"},
			[]string{"kir_native_array_at_"},
		},
		{
			"runtime column", effectConstant(0), ownedVar("i", TypeU32),
			[]string{"kir_native_array_at_3((l0).samples[0LL], static_cast<std::uint64_t>(l1))"},
			[]string{"kir_native_field_at_"},
		},
		{
			"runtime row and column", ownedVar("i", TypeU32), ownedVar("i", TypeU32),
			[]string{"kir_native_array_at_3(kir_native_field_at_2_samples((l0), static_cast<std::uint64_t>(l1)), static_cast<std::uint64_t>(l1))"},
			[]string{"kir_native_array_at_2("},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := scalarWhileModule()
			load := Expression{Op: "native-struct-array-read", Type: TypeU32, Name: "samples",
				Arguments: []Expression{ownedVar("matrix", matrix), test.row, test.col}}
			m.Functions[0].Body = []Statement{
				ownedDeclare("matrix", Expression{Op: "native-struct-new", Type: matrix}),
				ownedDeclare("i", effectConstant(1)),
				ownedDeclare("value", load),
				ownedReturn(load),
			}
			cpp, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			code := string(cpp)
			if strings.Contains(code, "auto&& kir_receiver =") || strings.Contains(code, "auto&& kir_element") {
				t.Fatal("named scalar path retained a staging scope")
			}
			for _, part := range test.want {
				if !strings.Contains(code, part) {
					t.Errorf("missing %q", part)
				}
			}
			for _, part := range test.absent {
				if strings.Contains(code, part) {
					t.Errorf("unexpected %q", part)
				}
			}
			if test.row.Op == "variable" {
				if strings.Count(code, "auto& kir_native_field_at_2_samples(") != 2 || strings.Count(code, "@returns_into(parent)") != 2 {
					t.Fatal("expected a single mutable and const helper pair with reference contracts")
				}
				if strings.Index(code, "struct "+cppNativeStructName(matrix)+" {") > strings.Index(code, "auto& kir_native_field_at_2_samples(") {
					t.Fatal("accessor precedes complete receiver type")
				}
			}
		})
	}
}
