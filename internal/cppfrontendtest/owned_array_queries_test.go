package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayQueries(t *testing.T) {
	checkOwnedArrayQueriesMatrix(t, ownedArrayQueryFiles())
}

func checkOwnedArrayQueriesMatrix(t *testing.T, files map[string]string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if strings.HasPrefix(f.Name, "First") || strings.HasPrefix(f.Name, "Last") || strings.HasPrefix(f.Name, "Some") || strings.HasPrefix(f.Name, "Every") {
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("read-only query not forwarded", f.Name)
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
	h.WriteString("\nint main(){std::uint64_t x,y;std::int64_t n,a,b;while(std::cin>>x>>y>>n>>a>>b){")
	for _, f := range ownedArrayFamilies() {
		fn := functions["Query"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("query result missing")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"results", "flags", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing query field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,a,b);std::cout<<r.F%d.size()<<' ';for(const auto v:r.F%d)std::cout<<v<<' ';std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["results"], members["results"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayCrossInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row.x, row.y, n, row.a, row.b)
		for _, f := range ownedArrayFamilies() {
			results, values := ownedArrayQueryOracle(f, row, n)
			fmt.Fprint(&want, "12 ")
			for _, r := range results {
				fmt.Fprint(&want, r, " ")
			}
			fmt.Fprint(&want, "1 5 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: twelve query results and five unchanged payload observations per case; const owners, forwarding, empty/singleton and duplicate/NaN equality", len(rows), len(ownedArrayFamilies()))
}
