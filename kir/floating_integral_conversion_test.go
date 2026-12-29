package kir

import (
	"strings"
	"testing"
)

func TestFloatingIntegralConversionEmission(t *testing.T) {
	for _, from := range []Type{TypeF32, TypeF64} {
		for _, to := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
			conversion := Expression{Op: "convert", Target: string(to), Type: to, Arguments: []Expression{{Op: "variable", Name: "value", Type: from}}}
			entry := Expression{Op: "constant", Type: TypeI64, Value: "1"}
			m := Module{Version: Version, Name: "floatingIntegral", Entry: "entry", Functions: []Function{
				{Name: "Convert", Symbol: "convert_value", Parameters: []Value{{Name: "value", Type: from}}, Result: to, Body: []Statement{ownedReturn(conversion)}},
				{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(entry)}},
			}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatalf("%s to %s: %v", from, to, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			cpp, err := EmitCPP(decoded)
			want := "kir_float_integer<" + cppType(to) + ">(p0)"
			if err != nil || !strings.Contains(string(cpp), want) || !strings.Contains(string(cpp), "kir_trap();\n  return static_cast<To>(truncated);") {
				t.Fatalf("%s to %s: missing trapping conversion %q (%v)", from, to, want, err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatalf("%s to %s: retained Go backend accepted a floating conversion", from, to)
			}
		}
	}
	if got := cppCoerce(TypeI32, TypeF64, "next()"); got != "kir_float_integer<std::int32_t>(next())" {
		t.Fatal("unexpected conversion spelling", got)
	}
}
