package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendMixedIntegerPromotions(t *testing.T) {
	checkScalarParity(t, "integer_promotion")
}

func TestCPPFrontendIntegerPromotionMatrix(t *testing.T) {
	// [conv.prom] and [expr.arith.conv]: every operand narrower than int,
	// including two operands of the same narrow type, promotes to int.
	types := []string{"int8_t", "uint8_t", "int16_t", "uint16_t", "int32_t", "uint32_t", "int64_t", "uint64_t"}
	want := [8][8]int{
		{4, 4, 4, 4, 4, 5, 6, 7},
		{4, 4, 4, 4, 4, 5, 6, 7},
		{4, 4, 4, 4, 4, 5, 6, 7},
		{4, 4, 4, 4, 4, 5, 6, 7},
		{4, 4, 4, 4, 4, 5, 6, 7},
		{5, 5, 5, 5, 5, 5, 6, 7},
		{6, 6, 6, 6, 6, 6, 6, 7},
		{7, 7, 7, 7, 7, 7, 7, 7},
	}
	var src strings.Builder
	for i, a := range types {
		for j, b := range types {
			fmt.Fprintf(&src, "function sum%d%d(a: %s, b: %s): %s { return a + b; }\n", i, j, a, b, types[want[i][j]])
		}
	}
	src.WriteString("function result(): int64_t { return 0; }")
	module := standardTextModule(t, map[string]string{"main.pome": src.String()}, "main.pome", sourcecompiler.Options{})
	if got := len(module.Functions) - 1; got != len(types)*len(types) {
		t.Fatalf("expected all ordered pairs in KIR, got %d functions besides result", got)
	}
}
