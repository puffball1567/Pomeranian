package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayFold(t *testing.T) {
	checkOwnedArrayFoldMatrix(t, ownedArrayFoldFiles())
}

func checkOwnedArrayFoldMatrix(t *testing.T, files map[string]string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "Hash") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("read-only fold not forwarded", f.Name)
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
		fn := functions["Fold"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing fold record")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"hashes", "counts", "flags", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing fold field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n);WriteValues(r.F%d);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["hashes"], members["counts"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row[0], row[1], n)
		for _, f := range ownedArrayFamilies() {
			hashes, values := ownedArrayFoldOracle(f, row[0], row[1], n)
			fmt.Fprint(&want, "4 ")
			for _, v := range hashes {
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprint(&want, "2 ", n, " ", n, " 1 9 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: six folds, four hashes, two record counts, four folded payloads and five unchanged inputs; empty/singleton, direction, independent seeds and record accumulators", len(rows), len(ownedArrayFamilies()))
}
