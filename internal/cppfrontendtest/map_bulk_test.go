package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapBulk(t *testing.T) {
	if !t.Run("Transport", testMapBulkTransport) || !t.Run("Rejections", testMapBulkRejections) {
		return
	}
	ok := t.Run("Matrix", testMapBulkMatrix)
	ok = t.Run("Effects", testMapBulkEffects) && ok
	ok = t.Run("Modules", testMapBulkModules) && ok
	if ok {
		t.Run("CompilerMemory", testMapBulkCompilerMemory)
	}
}

func testMapBulkTransport(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		m := floatingClassificationModule(t, mapBulkSource(profiles[first:min(first+30, len(profiles))]))
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	floatingClassificationModule(t, mapBulkEffectsSource)
}

func testMapBulkMatrix(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		t.Run(fmt.Sprintf("batch%d", first/30), func(t *testing.T) {
			batch := profiles[first:min(first+30, len(profiles))]
			m := floatingClassificationModule(t, mapBulkSource(batch))
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			functions := map[string]kir.Function{}
			for _, f := range m.Functions {
				functions[f.Name] = f
			}
			writer, _, ok := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
			if !ok {
				t.Fatal("writer missing")
			}
			var harness strings.Builder
			harness.WriteString(writer)
			harness.WriteString(mapBulkWriterCPP)
			harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n,m;while(std::cin>>seed>>n>>m){")
			for _, p := range batch {
				f := functions[fmt.Sprintf("Bulk%d", p.id)]
				index, _, ok := kir.RecordFieldInfo(f.Result, "ok")
				if !ok {
					t.Fatal("missing ok")
				}
				fmt.Fprintf(&harness, "{const auto result=%s(seed,n,m);WriteValue(result.F%d);", f.Symbol, index)
				for _, field := range []string{"checked", "base", "right", "merged", "self"} {
					index, _, ok := kir.RecordFieldInfo(f.Result, field)
					if !ok {
						t.Fatal(field)
					}
					fmt.Fprintf(&harness, "WriteMap(result.F%d);", index)
				}
				harness.WriteString("}")
			}
			harness.WriteString("std::cout<<'\\n';}}\n")
			cpp = append(cpp, []byte(harness.String())...)
			var input, want strings.Builder
			for _, row := range mapBulkInputs() {
				fmt.Fprintln(&input, row.seed, row.n, row.m)
				for _, p := range batch {
					ok, tables := mapBulkExpected(p, row)
					fmt.Fprint(&want, boolDigit(ok), " ")
					for _, table := range tables {
						writeMapBulk(&want, table)
					}
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d distinct seed/length tuples × %d profiles; five full key/value-associated maps plus checked status", len(mapBulkInputs()), len(batch))
		})
	}
}

func testMapBulkEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mapBulkEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n,m;while(std::cin>>n>>m)std::cout<<%s(n,m)<<' '<<%s()<<' '<<%s(n==m)<<' '<<%s()<<' '<<%s()<<' '<<%s(n)<<'\\n';}\n", symbols["Ordered"], symbols["Independent"], symbols["Discard"], symbols["Owner"], symbols["Taken"], symbols["Callback"])
	cpp = append(cpp, []byte(harness)...)
	var input, want strings.Builder
	independent := len("last-owned-012345678901234567890")*10000 + len("replacement")*100 + len("tail")*10 + len("changed")
	for n := 0; n <= 3; n++ {
		for m := 0; m <= 3; m++ {
			fmt.Fprintln(&input, n, m)
			fmt.Fprintln(&want, mapBulkEffectsExpected(n, m), independent, 2, 122, 9, 2)
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("16 length pairs: left-to-right once-only effects, ordinary mismatch, independent strings/storage, discard/void arrow/guard, owner borrow and consume, callback")
}
