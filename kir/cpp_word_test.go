package kir

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

type cppWordCase struct {
	op        string
	unary     bool
	reference string
}

func checkCPPWordExpressions(t *testing.T, cases []cppWordCase) {
	t.Helper()
	checkCPPWordMatrix(t, func(typ Type) []cppWordComparison {
		var comparisons []cppWordComparison
		for _, tc := range cases {
			e := effectBinary(tc.op, typ, ownedVar("x", typ), ownedVar("y", typ))
			if tc.unary {
				e.Op, e.Arguments = "unary", e.Arguments[:1]
			}
			comparisons = append(comparisons, cppWordComparison{expression: e, reference: tc.reference})
		}
		return comparisons
	})
}

type cppWordComparison struct {
	expression Expression
	reference  string
}

// Test the type of each emitted expression before assignment can hide
// promotions.
func checkCPPWordMatrix(t *testing.T, cases func(Type) []cppWordComparison) {
	t.Helper()
	harness, err := os.ReadFile("testdata/word_cpp20.cpp")
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	source.WriteString("// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n")
	source.WriteString(cppPrelude)
	source.Write(harness)
	source.WriteString("\nint main() {\n")
	for _, typ := range []Type{TypeU8, TypeI8, TypeU16, TypeI16, TypeU32, TypeI32, TypeU64, TypeI64} {
		fmt.Fprintf(&source, "  if (!check<%s>([](%s x, %s y) {\n", cppType(typ), cppType(typ), cppType(typ))
		source.WriteString("    const auto a = static_cast<std::uint64_t>(x), b = static_cast<std::uint64_t>(y);\n")
		for _, tc := range cases(typ) {
			got, err := emitCPPExpression(tc.expression, map[string]string{"x": "x", "y": "y"}, nil)
			if err != nil || !strings.HasPrefix(got, "static_cast<") {
				t.Fatalf("%s %s: %s, %v", typ, tc.expression.Operator, got, err)
			}
			fmt.Fprintf(&source, "    static_assert(std::is_same_v<decltype(%s), %s>);\n", got, cppType(typ))
			fmt.Fprintf(&source, "    if (%s != static_cast<%s>(%s)) return false;\n", got, cppType(typ), tc.reference)
		}
		source.WriteString("    return true;\n  })) return 1;\n")
	}
	source.WriteString("  return 0;\n}\n")
	runCPPWordChecks(t, source.String())
}

func runCPPWordChecks(t *testing.T, code string) {
	t.Helper()
	checkCPPScalarSource(t, code)
	for _, compiler := range []string{"clang++", "g++"} {
		t.Run(compiler, func(t *testing.T) {
			path := buildStandaloneCPP(t, []byte(code), compiler, []string{"-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all"})
			if out, err := exec.Command(path).CombinedOutput(); err != nil {
				t.Fatalf("fixed-width integer results: %v\n%s", err, out)
			}
		})
	}
}
