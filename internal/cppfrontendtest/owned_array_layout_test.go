package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayLayout(t *testing.T) {
	m := standardTextModule(t, ownedArrayLayoutFiles(), "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if (strings.HasPrefix(f.Name, "Swap") || strings.HasPrefix(f.Name, "Move") || strings.HasPrefix(f.Name, "Cut") || strings.HasPrefix(f.Name, "Clear")) && f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("layout operation lost mutable borrowing", f.Name)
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
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t a,b,n;while(std::cin>>x>>y>>a>>b>>n){")
	for _, f := range ownedArrayFamilies() {
		fmt.Fprintf(&h, "{const auto r=%s(x,y,a,b,n);std::cout<<r.F0<<' '<<r.F1<<' '<<r.F2<<' ';WriteValues(r.F3);}", names["Layout"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayLayoutInputs()
	for _, in := range rows {
		fmt.Fprintln(&input, in.x, in.y, in.from, in.to, in.count)
		for _, f := range ownedArrayFamilies() {
			flags, count, values := ownedArrayLayoutOracle(f, in)
			fmt.Fprint(&want, flags, " ", count, " ", count, " 15 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × %d payload types: fifteen payload observations, before-clear length, cleared count and nine-bit operation mask; all 25 valid source/destination pairs plus invalid signed extremes", len(rows), len(ownedArrayFamilies()))
}
