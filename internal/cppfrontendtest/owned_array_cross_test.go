package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayTransfer(t *testing.T) {
	m := standardTextModule(t, ownedArrayCrossFiles(), "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if strings.HasPrefix(f.Name, "Capacity") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("capacity must be read-only", f.Name)
		}
		if strings.HasPrefix(f.Name, "Transfer") || strings.HasPrefix(f.Name, "All") || strings.HasPrefix(f.Name, "Exchange") {
			for i := 0; i < 2; i++ {
				if f.Parameters[i].Ownership != kir.OwnershipBorrowMut {
					t.Fatal("both receivers must be mutable", f.Name, i)
				}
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
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t a,b;while(std::cin>>x>>y>>a>>b){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["Cross"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("cross result is not a record", fn.Result)
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"flags", "target", "source", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing result field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,a,b);std::cout<<r.F%d<<' '<<r.F%d<<' '<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["flags"], members["target"], members["source"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayCrossInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.x, row.y, row.a, row.b)
		for _, f := range ownedArrayFamilies() {
			flags, dn, sn, values := ownedArrayCrossOracle(f, row)
			fmt.Fprint(&want, flags, " ", dn, " ", sn, " 26 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: 26 payloads, two lengths and fifteen-bit flags; all six valid cross-array exchange pairs and signed extremes", len(rows), len(ownedArrayFamilies()))
}
