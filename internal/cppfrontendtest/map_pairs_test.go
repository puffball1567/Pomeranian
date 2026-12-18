package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapPairsTransport(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for start := 0; start < len(profiles); start += 30 {
		batch := profiles[start:min(start+30, len(profiles))]
		var forms [][]byte
		for _, explicit := range []bool{false, true} {
			module := floatingClassificationModule(t, mapPairsSource(batch, explicit))
			encoded, _, err := kir.Encode(module)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := kir.Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(decoded)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Fatal("unstable Map pairs transport", err)
			}
			if _, err = kir.EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			forms = append(forms, encoded)
		}
		if !bytes.Equal(forms[0], forms[1]) {
			t.Fatal("direct Map pair loop differs from explicit snapshot KIR", start)
		}
	}
	t.Log("120 key/value profiles retain canonical KIR across direct and explicit pair iteration")
}

func TestCPPFrontendMapPairs(t *testing.T) {
	profiles := mapEntriesNativeProfiles()
	module := floatingClassificationModule(t, mapPairsSource(profiles, false))
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, fn := range module.Functions {
		functions[fn.Name] = fn
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(mapBulkWriterCPP)
	for _, profile := range profiles {
		fmt.Fprintf(&harness, `
template<typename T> static void WritePairs%d(const T& pairs){
  std::unordered_map<%s,%s> table;
  for(const auto& pair:pairs)table.insert_or_assign(pair.F0,pair.F1);
  if(table.size()!=pairs.size()){std::cout<<"duplicate-pair ";return;}
  WriteMap(table);
}
`, profile.id, profile.key.cpp, profile.value.cpp)
	}
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, profile := range profiles {
		fn := functions[fmt.Sprintf("Pairs%d", profile.id)]
		fmt.Fprintf(&harness, "{const auto result=%s(seed,n);", fn.Symbol)
		for _, field := range []string{"before", "roundtrip", "after", "saved", "copied", "visited", "changed"} {
			slot := collectionResultSlot(t, fn.Result, field)
			if field == "saved" || field == "copied" || field == "visited" {
				fmt.Fprintf(&harness, "WritePairs%d(result.%s);", profile.id, slot)
			} else {
				fmt.Fprintf(&harness, "WriteMap(result.%s);", slot)
			}
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	rows := mapSnapshotInputs()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, profile := range profiles {
			for _, table := range mapPairsExpected(profile, row) {
				writeMapBulk(&want, table)
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs × %d native profiles, seven complete maps or paired snapshots", len(rows), len(profiles))
}

func TestCPPFrontendMapPairsEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, mapPairsEffects)
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){")
	fmt.Fprintf(&harness, "for(auto value:%s(n))std::cout<<value<<' ';", names["Observe"])
	for _, name := range []string{"Nested", "Labels", "Early", "Shadow"} {
		fmt.Fprintf(&harness, "std::cout<<%s()<<' ';", names[name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for n := 0; n <= 3; n++ {
		fmt.Fprintln(&input, n)
		table := map[string]string{}
		if n > 0 {
			table["a\x00🐱"] = "first-owned-012345678901234567890"
		}
		if n > 1 {
			table["b"] = "tail"
		}
		total := 0
		for key, value := range table {
			total += len(key) + 2*len(value)
		}
		nested := len("updated") + 3 + 8 + 4 + 2
		early := len("only") + len("owned-012345678901234567890")
		fmt.Fprintf(&want, "111 %d 0 %d 2 %d 10 \n", total, nested, early)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}
