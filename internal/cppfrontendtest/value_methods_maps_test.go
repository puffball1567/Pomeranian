package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testValueMapMethodTransport(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		m := floatingClassificationModule(t, valueMapMethodSource(profiles[first:min(first+30, len(profiles))]))
		if _, err := kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("120 key/value signatures checked in four graphs; native selection is reported separately")
}

func testValueMapMethodNative(t *testing.T) {
	profiles := mapEntriesNativeProfiles()
	m := floatingClassificationModule(t, valueMapMethodSource(profiles))
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || string(data) != string(again) {
		t.Fatal("unstable Map method transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range decoded.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(mapBulkWriterCPP)
	harness.WriteString(mapSnapshotsCanonicalCPP)
	for _, p := range profiles {
		fmt.Fprintf(&harness, `template<typename T>static void WriteEntries%d(const T& entries){std::unordered_map<%s,%s> table;for(const auto& e:entries)table.insert_or_assign(e.F0,e.F1);if(table.size()!=entries.size()){std::cout<<"duplicate-entry ";return;}WriteMap(table);}`, p.id, p.key.cpp, p.value.cpp)
	}
	harness.WriteString(`int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){`)
	for _, p := range profiles {
		f := functions[fmt.Sprintf("MethodMap%d", p.id)]
		fmt.Fprintf(&harness, `{const auto row=%s(seed,n);`, f.Symbol)
		for _, name := range []string{"original", "updated", "deleted", "merged", "walked", "indexed", "keys", "values", "entries", "read", "has"} {
			field, typ, ok := kir.RecordFieldInfo(f.Result, name)
			if !ok {
				t.Fatal(name)
			}
			switch name {
			case "keys", "values":
				fmt.Fprintf(&harness, "WriteCanonical(row.F%d);", field)
			case "entries":
				fmt.Fprintf(&harness, "WriteEntries%d(row.F%d);", p.id, field)
			case "read":
				a, _, _ := kir.RecordFieldInfo(typ, "ok")
				b, _, _ := kir.RecordFieldInfo(typ, "value")
				fmt.Fprintf(&harness, "WriteValue(row.F%d.F%d);WriteValue(row.F%d.F%d);", field, a, field, b)
			case "has":
				fmt.Fprintf(&harness, "WriteValue(row.F%d);", field)
			default:
				fmt.Fprintf(&harness, "WriteMap(row.F%d);", field)
			}
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, p := range profiles {
			r := valueMapMethodExpected(p, row)
			for _, m := range r.maps {
				writeMapBulk(&want, m)
			}
			writeCollection(&want, canonicalSnapshot(r.keys))
			writeCollection(&want, canonicalSnapshot(r.values))
			writeMapBulk(&want, r.maps[0])
			fmt.Fprint(&want, collectionToken(r.ok).token, " ", r.read.token, " ", collectionToken(r.has).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("96 rows × %d selected profiles across ten key/twelve value families; six complete maps, three snapshots and three read/presence observations match handwritten Go; order normalized only in the test protocol", len(profiles))
}
