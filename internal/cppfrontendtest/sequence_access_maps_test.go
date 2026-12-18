package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func sequenceMapSource(profiles []mapSnapshotProfile) string {
	var s strings.Builder
	for _, p := range profiles {
		fmt.Fprintf(&s, `function Sizes%d(seed:uint64,n:uint32):[7]int64{let table=new Map<%s,%s>();`, p.id, p.key.name, p.value.name)
		for i := 0; i < 5; i++ {
			fmt.Fprintf(&s, `if(n>%d){table=table.set(%s,%s);}`, i, p.key.items[i], p.value.items[i])
		}
		fmt.Fprintf(&s, `const updated=table.set(%s,%s);const deleted=updated.delete(%s);const rhs=new Map<%s,%s>().set(%s,%s).set(%s,%s);const merged=table.merge(rhs);return [table.size,updated.size,deleted.size,merged.size,table.keys().length,table.values().length,table.entries().length];}`, p.key.items[0], p.value.items[4], p.key.items[1], p.key.name, p.value.name, p.key.items[0], p.value.items[3], p.key.items[2], p.value.items[4])
	}
	s.WriteString(`function result():int64{return 0;}`)
	return s.String()
}

func testSequenceMapSizes(t *testing.T) {
	profiles := mapEntriesNativeProfiles()
	m := floatingClassificationModule(t, sequenceMapSource(profiles))
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h strings.Builder
	h.WriteString(writer)
	h.WriteString(`int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){`)
	for _, p := range profiles {
		symbol := ""
		for _, f := range m.Functions {
			if f.Name == fmt.Sprintf("Sizes%d", p.id) {
				symbol = f.Symbol
			}
		}
		if symbol == "" {
			t.Fatal(p.id)
		}
		fmt.Fprintf(&h, `for(auto count:%s(seed,n))WriteValue(count);`, symbol)
	}
	h.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, p := range profiles {
			r := valueMapMethodExpected(p, row)
			for _, m := range r.maps[:4] {
				fmt.Fprint(&want, len(m), " ")
			}
			for i := 0; i < 3; i++ {
				fmt.Fprint(&want, len(r.maps[0]), " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("96 rows × %d selected profiles × seven size/length observations match handwritten Go; ten key/twelve value families", len(profiles))
}
