package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayMap(t *testing.T) {
	checkOwnedArrayMapMatrix(t, ownedArrayMapFiles())
}

func checkOwnedArrayMapMatrix(t *testing.T, files map[string]string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "Expand") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("read-only map not forwarded", f.Name)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n;while(std::cin>>x>>y>>n){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["Convert"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing map record")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"lengths", "indices", "matches", "flags", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing map field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n);WriteValues(r.F%d);WriteValues(r.F%d);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["lengths"], members["indices"], members["matches"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row[0], row[1], n)
		for _, f := range ownedArrayFamilies() {
			lengths, indices, matches, values := ownedArrayMapOracle(f, row[0], row[1], n)
			for _, group := range [][]int{lengths, indices} {
				fmt.Fprint(&want, len(group), " ")
				for _, v := range group {
					fmt.Fprint(&want, v, " ")
				}
			}
			fmt.Fprint(&want, "5 ")
			for _, v := range matches {
				bit := 0
				if v {
					bit = 1
				}
				fmt.Fprint(&want, bit, " ")
			}
			fmt.Fprint(&want, "1 41 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: six maps/flatMaps, 41 payload snapshots, fifteen indices, five boolean results and six lengths; independent output mutation and original owners preserved", len(rows), len(ownedArrayFamilies()))
}
