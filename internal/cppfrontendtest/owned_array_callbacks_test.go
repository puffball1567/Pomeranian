package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayCallbacks(t *testing.T) {
	m := standardTextModule(t, ownedArrayCallbackFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		fn := functions["Visit"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing callback result record")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		for _, name := range []string{"counts", "flags", "values"} {
			if _, ok := members[name]; !ok {
				t.Fatal("missing field", name)
			}
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,a,b);WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["counts"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayCrossInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.x, row.y, row.a, row.b)
		for _, f := range ownedArrayFamilies() {
			counts, values := ownedArrayCallbackOracle(f, row)
			fmt.Fprint(&want, "7 ")
			for _, n := range counts {
				fmt.Fprint(&want, n, " ")
			}
			fmt.Fprint(&want, "1 10 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: ten payloads and seven operation counts, original-index retention, independent scalar captures and capacity stability", len(rows), len(ownedArrayFamilies()))
}
