package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayFind(t *testing.T) {
	m := standardTextModule(t, ownedArrayFindAliases(ownedArrayFindFiles()), "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "First") || strings.HasPrefix(f.Name, "Last") {
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("find must forward a read-only borrow", f.Name)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n,a,b;while(std::cin>>x>>y>>n>>a>>b){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["QueryFind"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing results")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,a,b);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["oks"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayCrossInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row.x, row.y, n, row.a, row.b)
		for _, f := range ownedArrayFamilies() {
			oks, values := ownedArrayFindOracle(f, row, n)
			fmt.Fprint(&want, "6 ")
			for _, ok := range oks {
				v := 0
				if ok {
					v = 1
				}
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprint(&want, "1 15 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload families: ten forward/reverse value searches, six presence flags and fifteen independent value snapshots; original owners/capacity preserved", len(rows), len(ownedArrayFamilies()))
}

func TestCPPFrontendOwnedArrayFindCanonicalIR(t *testing.T) {
	explicit := standardTextModule(t, ownedArrayFindFiles(), "main.kirsrc", sourcecompiler.Options{})
	aliases := standardTextModule(t, ownedArrayFindAliases(ownedArrayFindFiles()), "main.kirsrc", sourcecompiler.Options{})
	a, _, err := kir.Encode(explicit)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := kir.Encode(aliases)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("explicit and standard find forms must produce identical canonical KIR")
	}
}
