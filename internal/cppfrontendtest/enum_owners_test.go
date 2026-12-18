package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendEnumOwners(t *testing.T) {
	nativeEnumCatalog(t)
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumOwnerSource()}, "main.kirsrc", sourcecompiler.Options{})
	var input, want strings.Builder
	rows := enumFlagInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, oracle := range enumOwnerOracles {
			for _, v := range oracle(row[0], row[1]) {
				fmt.Fprint(&want, v, " ")
			}
		}
		want.WriteString("0\n")
	}
	checkMapNativeModes(t, nativeEnumHarness(t, m), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d input pairs x eight enum payloads = %d cases, 29 observations each: Box/Ref, scalar snapshots, owner arrays, cloning, callbacks, sorting and extraction match handwritten Go", len(rows), len(rows)*8)
}
func TestCPPFrontendEnumOwnersTransport(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumOwnerSource()}, "main.kirsrc", sourcecompiler.Options{})
	a, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(a)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("enum ownership transport", err)
	}
}
