package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendEnumBits(t *testing.T) {
	nativeEnumCatalog(t)
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumBitSource()}, "main.kirsrc", sourcecompiler.Options{})
	var input, want strings.Builder
	rows := enumBitInputs()
	for _, r := range rows {
		fmt.Fprintln(&input, r[0], r[1])
		for _, oracle := range enumBitOracles {
			values := oracle(r[0], r[1])
			if len(values) != enumBitObservations {
				t.Fatal("enum bit observation count")
			}
			for _, value := range values {
				fmt.Fprint(&want, value, " ")
			}
		}
		want.WriteString("0\n")
	}
	checkMapNativeModes(t, enumMapKeyChecked(nativeEnumHarness(t, m)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d rows x eight enum widths = %d cases, 24 values each: counts, floor/width/single-bit, checked ceiling, rotations with eight count types, reversal and round trips match handwritten Go", len(rows), len(rows)*8)
}
