package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testMapEntriesNative(t *testing.T) {
	profiles := mapEntriesNativeProfiles()
	m := floatingClassificationModule(t, mapEntriesSource(profiles))
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(mapBulkWriterCPP)
	for _, p := range profiles {
		fmt.Fprintf(&harness, "template<typename T> static void WriteEntries%d(const T& entries){std::unordered_map<%s,%s> table;for(const auto& entry:entries)table.insert_or_assign(entry.F0,entry.F1);if(table.size()!=entries.size()){std::cout<<\"duplicate-snapshot \";return;}WriteMap(table);}\n", p.id, p.key.cpp, p.value.cpp)
	}
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, p := range profiles {
		f := functions[fmt.Sprintf("Entries%d", p.id)]
		fmt.Fprintf(&harness, "{const auto result=%s(seed,n);", f.Symbol)
		for _, name := range []string{"original", "roundtrip", "changed", "snapshot"} {
			field, _, ok := kir.RecordFieldInfo(f.Result, name)
			if !ok {
				t.Fatal(name)
			}
			if name == "snapshot" {
				fmt.Fprintf(&harness, "WriteEntries%d(result.F%d);", p.id, field)
			} else {
				fmt.Fprintf(&harness, "WriteMap(result.F%d);", field)
			}
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, p := range profiles {
			for _, table := range mapEntriesExpected(p, row) {
				writeMapBulk(&want, table)
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("96 tuples × %d native Map profiles covering all ten key and twelve value families; four complete associated maps/snapshots; order normalized only by test protocol", len(profiles))
}

func testMapEntriesEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mapEntriesEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;bool flag;while(std::cin>>n>>flag)std::cout<<%s(n)<<' '<<%s(n)<<' '<<%s(n,flag)<<' '<<%s()<<' '<<%s()<<' '<<%s()<<'\\n';}\n", symbols["Ordered"], symbols["Visit"], symbols["Drop"], symbols["Owner"], symbols["Consume"], symbols["Shadow"])
	cpp = append(cpp, []byte(harness)...)
	var input, want strings.Builder
	for n := 0; n <= 3; n++ {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, n, boolDigit(flag))
			size := min(n, 2)
			from := min(n, 1)
			if n == 3 {
				from = 2
			}
			total := 0
			if n > 0 {
				total += len("a\x00🐱") + len("first-owned-012345678901234567890")
			}
			if n > 1 {
				total += len("b") + len("tail")
			}
			fmt.Fprintln(&want, 1200+size*10+from, total, size, 11, 9, 10)
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
