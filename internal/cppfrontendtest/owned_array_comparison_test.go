package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayComparison(t *testing.T) {
	m := standardTextModule(t, ownedArrayComparisonFiles(true), "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "Same") || strings.HasPrefix(f.Name, "Prefix") || strings.HasPrefix(f.Name, "Suffix") {
			if f.Parameters[0].Ownership != kir.OwnershipBorrow || f.Parameters[1].Ownership != kir.OwnershipBorrow {
				t.Fatal("comparison must borrow both arrays", f.Name)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n,m;while(std::cin>>x>>y>>n>>m){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["Compare"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing result")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,m);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["results"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n, m := i%6, i/6%6
		fmt.Fprintln(&input, row[0], row[1], n, m)
		for _, f := range ownedArrayFamilies() {
			results, values := ownedArrayComparisonOracle(f, row[0], row[1], n, m)
			fmt.Fprint(&want, "12 ")
			for _, v := range results {
				bit := 0
				if v {
					bit = 1
				}
				fmt.Fprint(&want, bit, " ")
			}
			fmt.Fprint(&want, "1 10 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload families: twelve value/forward/reverse/self/empty comparisons and ten unchanged payload observations; both owners/capacities preserved; NaNs and signed zero match handwritten Go", len(rows), len(ownedArrayFamilies()))
}

func TestCPPFrontendOwnedArrayComparisonCanonicalIR(t *testing.T) {
	var first []byte
	for _, methods := range []bool{false, true} {
		m := standardTextModule(t, ownedArrayComparisonFiles(methods), "main.kirsrc", sourcecompiler.Options{})
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = data
		} else if !bytes.Equal(first, data) {
			t.Fatal("method/global and explicit comparison forms differ")
		}
	}
}
