package kir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestBitTransformReversalWidths(t *testing.T) {
	harness, err := os.ReadFile("testdata/bit_reverse_cpp20.cpp")
	if err != nil {
		t.Fatal(err)
	}
	var source, body strings.Builder
	source.WriteString("// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n")
	source.WriteString(cppPrelude)
	var fn Function
	body.WriteString("int main() {\n")
	for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
		transform := func(op string) string {
			e := Expression{Op: "bit-transform", Operator: op, Type: typ, Arguments: []Expression{ownedVar("x", typ)}}
			fn.Body = append(fn.Body, ownedReturn(e))
			got, err := emitCPPExpression(e, map[string]string{"x": "x"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
		bits, bytes := transform("reverseBits"), transform("reverseBytes")
		fmt.Fprintf(&body, `  if (!check_reversal<%[1]s>([](%[1]s x, %[1]s bits, %[1]s bytes) {
    static_assert(std::is_same_v<decltype(%[2]s), %[1]s>);
    static_assert(std::is_same_v<decltype(%[3]s), %[1]s>);
    return %[2]s == bits && %[3]s == bytes;
  })) return 1;
`, cppType(typ), bits, bytes)
	}
	body.WriteString("  return 0;\n}\n")
	cleanup := cppReversalPrelude(Module{Functions: []Function{fn}}, &source)
	source.Write(harness)
	source.WriteString(body.String())
	source.WriteString(cleanup)
	runCPPWordChecks(t, source.String())
}

func TestBitTransformRotationOrder(t *testing.T) {
	for _, op := range []string{"rotateLeft", "rotateRight"} {
		e := Expression{Op: "bit-transform", Operator: op, Type: TypeU32, Arguments: []Expression{ownedVar("x", TypeU32), ownedVar("n", TypeI64)}}
		args := []string{"value", "count"}
		if got := emitCPPBitTransform(e, args); strings.Contains(got, "[&]") || !strings.Contains(got, "std::rot") {
			t.Fatal("unexpected staging", got)
		}
		e.Arguments[1] = ownedCall("change", TypeI64)
		args[1] = "change()"
		got := emitCPPBitTransform(e, args)
		if strings.Count(got, "change()") != 1 || !strings.Contains(got, "kir_bits_value = value; const auto kir_bits_count = change();") {
			t.Fatal("count must run once after reading the value", got)
		}
	}
}
