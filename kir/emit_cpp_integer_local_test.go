package kir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestCPPIntegerLocalWidths(t *testing.T) {
	harness, err := os.ReadFile("testdata/integer_boundaries_cpp20.cpp")
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	source.WriteString("// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n")
	source.WriteString(cppPrelude + cppIntegerLimitsPrelude + cppIntegerAlignmentPrelude)
	source.Write(harness)
	source.WriteString("int main() {\n")
	bindings := map[string]string{"x": "x", "a": "a"}
	emit := func(e Expression, typ, name string) {
		code := cppIntegerLocal(&source, "    ", name, e, bindings, bindings)
		if code == "" {
			t.Fatal("missing local initializer for", e.Op)
		}
		fmt.Fprintf(&source, "    const %s %s = %s;\n", typ, name, code)
	}
	types := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, from := range types {
		args := []Expression{ownedVar("x", from)}
		fmt.Fprintf(&source, "  if (!visit_values<%s>([](%s x) {\n", cppType(from), cppType(from))
		for _, to := range types {
			source.WriteString("    {\n")
			emit(Expression{Op: "integer-convert-saturating", Type: to, Arguments: args}, cppType(to), "saturated")
			emit(Expression{Op: "integer-convert-checked", Type: integerSafeResultType(to), Arguments: args}, "Checked<"+cppType(to)+">", "converted")
			source.WriteString("    if (!conversion_matches(x, saturated, converted)) return false;\n    }\n")
		}
		if _, signed := integerTypeWidth(from); !signed {
			typ := "Checked<" + cppType(from) + ">"
			e := Expression{Op: "integer-bit-ceil-checked", Type: integerSafeResultType(from), Arguments: args}
			emit(e, typ, "capacity")
			source.WriteString("    if (!ceiling_matches(x, capacity)) return false;\n")
			fmt.Fprintf(&source, "    for (unsigned i = 0; i < sizeof(x)*CHAR_BIT; ++i) {\n      const auto bit = static_cast<%[1]s>(std::uint64_t{1} << i);\n      for (auto a : {bit, static_cast<%[1]s>(bit - 1)}) {\n", cppType(from))
			e.Arguments = append(args, ownedVar("a", from))
			e.Op = "integer-align-up"
			emit(e, typ, "up")
			e.Op = "integer-align-down"
			emit(e, typ, "down")
			source.WriteString("      if (!alignment_matches(x, a, up, down)) return false;\n    }}\n")
		}
		source.WriteString("    return true;\n  })) return 1;\n")
	}
	source.WriteString("  return 0;\n}\n")
	runCPPWordChecks(t, source.String())
}

func TestCPPIntegerLocalReadBoundaries(t *testing.T) {
	bindings := map[string]string{"x": "x"}
	for _, arg := range []Expression{ownedCall("input", TypeU32), ownedVar("x", TypeU32)} {
		e := Expression{Op: "integer-convert-checked", Type: integerSafeResultType(TypeI8), Arguments: []Expression{arg}}
		var out strings.Builder
		reads := map[string]string{"x": cppContractRead("x", TypeU32, true)}
		if got := cppIntegerLocal(&out, "", "value", e, bindings, reads); got != "" || out.Len() != 0 {
			t.Fatalf("duplicated a call or a checked read: %s %s", out.String(), got)
		}
	}
}

func TestCPPIntegerLocalCeilingOnly(t *testing.T) {
	// A module using just bitCeil does not instantiate the conversion bounds.
	value := Expression{Op: "bit-shape", Operator: "bitCeil", Type: TypeU8,
		Arguments: []Expression{{Op: "constant", Type: TypeU8, Value: "127"}}}
	m := testRecordModule()
	m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeU8, ExportC: true, Body: []Statement{ownedReturn(value)}}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	runCPPWordChecks(t, string(code)+"\nint main() { return result() == 128 ? 0 : 1; }\n")
}
