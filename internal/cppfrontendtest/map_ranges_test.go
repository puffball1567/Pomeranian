package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapRanges(t *testing.T) {
	if !t.Run("Transport", testMapRangesTransport) || !t.Run("Rejections", testMapRangesRejections) {
		return
	}
	ok := t.Run("Matrix", testMapRangesMatrix)
	ok = t.Run("Effects", testMapRangesEffects) && ok
	ok = t.Run("Modules", testMapRangesModules) && ok
	ok = t.Run("Library", testMapRangesLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testMapRangesCompilerMemory)
	}
}

func testMapRangesTransport(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		batch := profiles[first:min(first+30, len(profiles))]
		var encoded [][]byte
		for _, explicit := range []bool{false, true} {
			m := floatingClassificationModule(t, mapRangesSource(batch, explicit))
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable range transport", err)
			}
			if _, err = kir.EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			encoded = append(encoded, data)
		}
		if !bytes.Equal(encoded[0], encoded[1]) {
			t.Fatal("constructor/direct Map range differs from explicit entry snapshot KIR", first)
		}
	}
	floatingClassificationModule(t, mapRangesEffectsSource)
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), mapRangesLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "range_api"); err != nil {
		t.Fatal(err)
	}
	for i, c := range mapRangesCompilerCases() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid raw rejection scaffold", i, err, diag)
			}
		} else if err != nil || diag != "" || len(out) == 0 {
			t.Fatal("invalid raw serialization scaffold", i, err, diag)
		}
	}
	t.Log("all 120 constructor/Map-range profiles produce byte-identical KIR to explicit mapFromEntries/mapEntries; contextual literals checked too")
}

func testMapRangesMatrix(t *testing.T) {
	profiles := mapEntriesNativeProfiles()
	m := floatingClassificationModule(t, mapRangesSource(profiles, false))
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
		fmt.Fprintf(&harness, `template<typename T> static void WriteInput%d(const T& entries){std::cout<<entries.size()<<' ';for(const auto& entry:entries){WriteValue(entry.F0);WriteValue(entry.F1);}}
template<typename T> static void WriteVisited%d(const T& entries){std::unordered_map<%s,%s> table;for(const auto& entry:entries)table.insert_or_assign(entry.F0,entry.F1);if(entries.size()!=table.size()){std::cout<<"duplicate-visit ";return;}WriteMap(table);}
`, p.id, p.id, p.key.cpp, p.value.cpp)
	}
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, p := range profiles {
		f := functions[fmt.Sprintf("Range%d", p.id)]
		fmt.Fprintf(&harness, "{const auto result=%s(seed,n);", f.Symbol)
		for _, name := range []string{"input", "built", "after", "rebuilt", "literal", "visited"} {
			index, _, ok := kir.RecordFieldInfo(f.Result, name)
			if !ok {
				t.Fatal(name)
			}
			switch name {
			case "input":
				fmt.Fprintf(&harness, "WriteInput%d(result.F%d);", p.id, index)
			case "visited":
				fmt.Fprintf(&harness, "WriteVisited%d(result.F%d);", p.id, index)
			default:
				fmt.Fprintf(&harness, "WriteMap(result.F%d);", index)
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
			entries, tables := mapRangesExpected(p, row)
			fmt.Fprint(&want, len(entries), " ")
			for _, entry := range entries {
				fmt.Fprint(&want, entry.key.token, " ", entry.value.token, " ")
			}
			for _, table := range tables {
				writeMapBulk(&want, table)
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 tuples × 21 native profiles; complete input, literal/constructed/rebound maps and visited key/value associations; erase/reinsert during snapshot iteration")
}

func testMapRangesEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mapRangesEffectsSource)
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t n;bool flag;while(std::cin>>n>>flag){")
	for _, name := range []string{"Construct", "Visit", "Breaks", "Mutable", "Early", "Indexed", "Drop", "Owner", "Consume", "Narrow"} {
		args := "n"
		if name == "Drop" {
			args = "n,flag"
		}
		if name == "Owner" || name == "Consume" || name == "Narrow" {
			args = ""
		}
		fmt.Fprintf(&harness, "std::cout<<%s(%s)<<' ';", symbols[name], args)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	var input, want strings.Builder
	for n := 0; n <= 5; n++ {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, n, boolDigit(flag))
			want.WriteString(strings.TrimSuffix(mapRangesEffectsExpected(n, flag), "\n") + " \n")
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
