package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArraySort(t *testing.T) {
	m := standardTextModule(t, ownedArraySortFiles(), "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if strings.HasPrefix(f.Name, "Sort") || strings.HasPrefix(f.Name, "Key") {
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("mutable sort not forwarded", f.Name)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n;while(std::cin>>x>>y>>n){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["Run"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing sort record")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"counts", "flags", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing result field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["counts"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row[0], row[1], n)
		for _, f := range ownedArrayFamilies() {
			fmt.Fprint(&want, "11 ")
			for stage := 0; stage < 11; stage++ {
				fmt.Fprint(&want, n, " ")
			}
			fmt.Fprint(&want, "1 55 ")
			for _, v := range ownedArraySortOracle(f, row[0], row[1], n) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: comparator plus ten key families, 55 payload observations and eleven counts per case; stable repeated ordering and empty/singleton inputs", len(rows), len(ownedArrayFamilies()))
}
