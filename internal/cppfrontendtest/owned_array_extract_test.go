package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayExtraction(t *testing.T) {
	m := standardTextModule(t, ownedArrayExtractionFiles(), "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if (strings.HasPrefix(f.Name, "Pop") || strings.HasPrefix(f.Name, "Shift") || strings.HasPrefix(f.Name, "Remove")) && f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("extraction lost mutable borrowing", f.Name)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range m.Functions {
		names[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range ownedArrayFamilies() {
		fmt.Fprintf(&h, "{const auto r=%s(x,y);std::cout<<r.F0<<' ';WriteValues(r.F1);}", names["Extract"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range ownedArrayFamilies() {
			fmt.Fprint(&want, "4095 11 ")
			for _, v := range ownedArrayExtractionOracle(f.values(row[0])[0], f.values(row[1])[0]) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × %d payload types: eleven payload observations and a twelve-bit operation mask", len(rows), len(ownedArrayFamilies()))
}
