package kir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Check both standalone expressions and the local initializer path against
// arithmetic in a wider type. No overflow intrinsic is used by the oracle.
func TestCPPOverflowWidths(t *testing.T) {
	var source strings.Builder
	source.WriteString("// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n")
	source.WriteString(cppPrelude + cppIntegerLimitsPrelude + cppOverflowPrelude + cppScalarConstraintPrelude)
	source.WriteString(emitCPPValueComparability(false, false, false))
	source.WriteString(emitCPPRecords([]Type{checkedArithmeticType(TypeU8)}))
	for _, file := range []string{"testdata/word_cpp20.cpp", "testdata/overflow_cpp20.cpp"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		source.Write(data)
	}
	source.WriteString("int main() {\n")
	reads := map[string]string{"x": "x", "y": "y"}
	for _, typ := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		fmt.Fprintf(&source, "  if (!check<%s>([](%s x, %s y) {\n", cppType(typ), cppType(typ), cppType(typ))
		args := []Expression{ownedVar("x", typ), ownedVar("y", typ)}
		for _, op := range []struct{ name, symbol string }{{"add", "+"}, {"sub", "-"}, {"mul", "*"}} {
			checked := Expression{Op: "checked-" + op.name, Type: checkedArithmeticType(typ), Arguments: args}
			saturated := Expression{Op: "saturating-" + op.name, Type: typ, Arguments: args}
			for _, local := range []bool{false, true} {
				source.WriteString("    {\n")
				emit := func(name string, e Expression) {
					var value string
					var err error
					if local && cppDirectOverflow(e) {
						value, err = cppOverflowLocal(&source, "      ", name, e, reads, nil, nil)
					} else {
						value, err = emitCPPExpression(e, reads, nil)
					}
					if err != nil {
						t.Fatal(err)
					}
					fmt.Fprintf(&source, "      %s %s = %s;\n", cppType(e.Type), name, value)
				}
				emit("checked", checked)
				emit("saturated", saturated)
				fmt.Fprintf(&source, "      if (!overflow_matches<'%s'>(x, y, checked, saturated)) return false;\n    }\n", op.symbol)
			}
		}
		source.WriteString("    return true;\n  })) return 1;\n")
	}
	source.WriteString("  return 0;\n}\n")
	runCPPWordChecks(t, source.String())
}

func TestCPPOverflowOperandOrder(t *testing.T) {
	functions := map[string]Function{"next": {Symbol: "next", Result: TypeU32}}
	for _, op := range []string{"checked-sub", "saturating-sub"} {
		e := Expression{Op: op, Type: TypeU32, Arguments: []Expression{ownedVar("x", TypeU32), ownedCall("next", TypeU32)}}
		if op == "checked-sub" {
			e.Type = checkedArithmeticType(TypeU32)
		}
		reads := map[string]string{"x": "read_first()"}
		effects := map[string]bool{"next": true}
		expression, err := emitCPPExpressionWithEffects(e, reads, functions, effects)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		local, err := cppOverflowLocal(&out, "", "result", e, reads, functions, effects)
		if err != nil {
			t.Fatal(err)
		}
		for _, code := range []string{expression, out.String() + local} {
			if strings.Count(code, "read_first()") != 1 || strings.Count(code, "next()") != 1 ||
				strings.Index(code, "read_first()") > strings.Index(code, "next()") || strings.Contains(code, "[&]") {
				t.Fatalf("unexpected operand sequencing: %s", code)
			}
		}
	}
}
