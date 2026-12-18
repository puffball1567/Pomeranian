package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testDynamicAggregateNative(t *testing.T) {
	var profiles []dynamicAggregateProfile
	for _, p := range dynamicAggregateProfiles() {
		if !p.fixed || p.leaf.name == "string" || p.leaf.name == "int64" {
			profiles = append(profiles, p)
		}
	}
	for first := 0; first < len(profiles); first += 7 {
		t.Run(fmt.Sprintf("batch%d", first/7), func(t *testing.T) {
			batch := profiles[first:min(first+7, len(profiles))]
			m := floatingClassificationModule(t, dynamicAggregateSource(batch))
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
			for _, p := range batch {
				body := "WriteValue(v[0]);WriteValue(v[1]);"
				if !p.fixed {
					body = "WriteValue(v.F0[0]);WriteValue(v.F0[1]);WriteValue(v.F1);"
				}
				fmt.Fprintf(&harness, "template<typename T> static void WriteAggregate%d(const T& v){%s}\ntemplate<typename T> static void WriteAggregates%d(const std::vector<T>& vs){std::cout<<vs.size()<<' ';for(const auto& v:vs)WriteAggregate%d(v);}\n", p.id, body, p.id, p.id)
			}
			harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
			for _, p := range batch {
				f := functions[fmt.Sprintf("Aggregate%d", p.id)]
				fmt.Fprintf(&harness, "{const auto result=%s(seed,n);", f.Symbol)
				for _, name := range []string{"original", "changed", "filtered", "doubled", "sorted", "rest", "spliced", "extracted", "miss", "ok", "index"} {
					field, _, found := kir.RecordFieldInfo(f.Result, name)
					if !found {
						t.Fatal(name)
					}
					switch name {
					case "extracted", "miss":
						fmt.Fprintf(&harness, "WriteAggregate%d(result.F%d);", p.id, field)
					case "ok", "index":
						fmt.Fprintf(&harness, "WriteValue(result.F%d);", field)
					default:
						fmt.Fprintf(&harness, "WriteAggregates%d(result.F%d);", p.id, field)
					}
				}
				harness.WriteString("}")
			}
			harness.WriteString("std::cout<<'\\n';}}\n")
			cpp = append(cpp, []byte(harness.String())...)
			var input, want strings.Builder
			for _, row := range mapSnapshotInputs() {
				fmt.Fprintln(&input, row.seed, row.n)
				for _, p := range batch {
					dynamicAggregateExpected(p, row, &want)
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("96 tuples × %d aggregate profiles; seven complete arrays, extraction/miss values, flags, IEEE-equality search; handwritten Go reference", len(batch))
		})
	}
}

func dynamicAggregatePreludeSources() []string {
	return []string{
		"function Unused(value:{rows:Array<[2]string>}):int64{return 0;}function result():int64{return 7;}",
		"function Unused(value:{callback:(xs:Array<[2]int64>)=>void}):int64{return 0;}function result():int64{return 7;}",
		"function result():int64{const empty:Array<{}> = [{}];const zeros:Array<[0]string> = [[]];return empty.length+zeros.length;}",
	}
}
func testDynamicAggregatePreludes(t *testing.T) {
	for i, source := range dynamicAggregatePreludeSources() {
		t.Run(fmt.Sprintf("shape%d", i), func(t *testing.T) {
			m := floatingClassificationModule(t, source)
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(cpp), "#include <array>") {
				t.Fatal("missing array prelude behind aggregate field")
			}
			harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry)
			want := "7\n"
			if i == 2 {
				want = "2\n"
			}
			checkMapNativeModes(t, append(cpp, []byte(harness)...), "", want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
		})
	}
}
