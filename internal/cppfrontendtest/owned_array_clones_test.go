package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayClones(t *testing.T) {
	m := standardTextModule(t, ownedArrayCloneFiles(true), "main.kirsrc", sourcecompiler.Options{})
	fs := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		fs[f.Name] = f
		if (strings.HasPrefix(f.Name, "Clone") && !strings.HasPrefix(f.Name, "Clones")) || strings.HasPrefix(f.Name, "Range") || strings.HasPrefix(f.Name, "Values") {
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("receiver must remain read-only borrowed", f.Name)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n,a,b,c;while(std::cin>>x>>y>>n>>a>>b>>c){")
	for _, f := range ownedArrayFamilies() {
		fn := fs["Clones"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing result")
		}
		members := map[string]int{}
		for i, v := range fields {
			members[v.Name] = i
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,a,b,c);std::cout<<r.F%d.size()<<' ';for(const auto v:r.F%d)std::cout<<v<<' ';std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["counts"], members["counts"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayRangeInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row.x, row.y, n, row.a, row.b, row.c)
		for _, f := range ownedArrayFamilies() {
			counts, values := ownedArrayCloneOracle(f, row, n)
			fmt.Fprint(&want, "4 ")
			for _, v := range counts {
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprint(&want, "1 20 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows x %d families: four counts, 20 snapshots, empty/full/clipped copies, independent mutations and retained source capacity match handwritten Go", len(rows), len(ownedArrayFamilies()))
}
func TestCPPFrontendOwnedArrayClonesCanonicalIR(t *testing.T) {
	var first []byte
	for _, methods := range []bool{false, true} {
		m := standardTextModule(t, ownedArrayCloneFiles(methods), "main.kirsrc", sourcecompiler.Options{})
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = data
		} else if !bytes.Equal(first, data) {
			t.Fatal("method/explicit IR differs")
		}
	}
}
