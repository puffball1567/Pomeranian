package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrayValueAccess(t *testing.T) {
	m := standardTextModule(t, ownedArrayValueAccessFiles(true), "main.kirsrc", sourcecompiler.Options{})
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
		fn := functions["Access"+f.name]
		fields, ok := kir.RecordInfo(fn.Result)
		if !ok {
			t.Fatal("missing access result")
		}
		members := map[string]int{}
		for i, field := range fields {
			members[field.Name] = i
		}
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,a,b);std::cout<<r.F%d.size()<<' ';for(const auto v:r.F%d)std::cout<<v<<' ';WriteValues(r.F%d);std::cout<<r.F%d<<' ';WriteValues(r.F%d);}", fn.Symbol, members["results"], members["results"], members["oks"], members["flags"], members["values"])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := ownedArrayCrossInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row.x, row.y, n, row.a, row.b)
		for _, f := range ownedArrayFamilies() {
			results, oks, values := ownedArrayValueAccessOracle(f, row, n)
			fmt.Fprint(&want, "9 ")
			for _, r := range results {
				fmt.Fprint(&want, r, " ")
			}
			fmt.Fprint(&want, "4 ")
			for _, ok := range oks {
				v := 0
				if ok {
					v = 1
				}
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprint(&want, "1 9 ")
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload families: nine value searches, four checked relative reads, nine payload snapshots; original owners/capacity retained; signed start extremes, uint64-max index, NaNs and signed zero", len(rows), len(ownedArrayFamilies()))
}

func TestCPPFrontendOwnedArrayValueAccessCanonicalIR(t *testing.T) {
	var baseline []byte
	for _, files := range []map[string]string{ownedArrayValueAccessFiles(false), ownedArrayValueAccessFiles(true)} {
		m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if baseline == nil {
			baseline = data
		} else if !bytes.Equal(baseline, data) {
			t.Fatal("method and explicit access forms must produce identical KIR")
		}
	}
}
