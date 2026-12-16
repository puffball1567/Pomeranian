package kir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestCPPByteOrderWidths(t *testing.T) {
	harness, err := os.ReadFile("testdata/byte_order_cpp20.cpp")
	if err != nil {
		t.Fatal(err)
	}
	const checks = "// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n"
	base := checks + cppPrelude + cppArrayPrelude + cppBitReversalPrelude + cppByteOrderPrelude
	t.Run("host", func(t *testing.T) {
		runCPPWordChecks(t, base+string(harness))
	})
	t.Run("portable", func(t *testing.T) {
		var source strings.Builder
		source.WriteString(base)
		// Exercise the mixed-endian fallback on a uniform-endian host.
		for _, typ := range []Type{TypeU8, TypeI8, TypeU16, TypeI16, TypeU32, TypeI32, TypeU64, TypeI64} {
			fmt.Fprintf(&source, "template <> inline constexpr bool kir_native_bytes<%s> = false;\n", cppType(typ))
		}
		source.Write(harness)
		runCPPWordChecks(t, source.String())
	})
}

func TestCPPByteOrderTemporary(t *testing.T) {
	bytes := ArrayType(4, TypeU8)
	fn := map[string]Function{"next": {Symbol: "next", Result: TypeU32}}
	for _, order := range []string{"le", "be"} {
		array := Expression{Op: "bytes-encode-" + order, Type: bytes, Arguments: []Expression{ownedCall("next", TypeU32)}}
		for _, e := range []Expression{
			{Op: "array-index", Type: TypeU8, Arguments: []Expression{array, effectConstant(0)}},
			{Op: "array-len", Type: TypeI64, Arguments: []Expression{array}},
			{Op: "bytes-decode-" + order, Type: TypeI32, Arguments: []Expression{array}},
		} {
			got, err := emitCPPExpression(e, nil, fn)
			if err != nil || strings.Count(got, "next()") != 1 || strings.Contains(got, "[&]") {
				t.Fatalf("unexpected %s evaluation: %v %s", e.Op, err, got)
			}
		}
	}
}
