package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapValues(t *testing.T) {
	m := standardTextModule(t, mapValueFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-comparable:")) {
		t.Fatal("map values transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Values", func(t *testing.T) { testMapValues(t, m, cpp) })
	t.Run("Keys", testMapValueKeys)
	t.Run("Effects", testMapValueEffects)
	t.Run("Dependencies", testMapValueDependencies)
	t.Run("Rejections", testMapValueRejections)
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := mapValueCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d raw frontend inputs", len(cases))
	})
}
func testMapValues(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("int main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);for(const auto& p:r.%s){WriteValues(p.F0);WriteValues(p.F1);WriteValue(p.F3);std::cout<<(p.F2!=nullptr)<<' ';}for(const auto& row:r.%s)WriteValues(row);for(const auto& row:r.%s)WriteValues(row);for(const auto v:r.%s)std::cout<<v<<' ';for(const auto v:r.%s)std::cout<<v<<' ';WriteValue(r.%s);}", fn.Symbol, collectionResultSlot(t, fn.Result, "packets"), collectionResultSlot(t, fn.Result, "rows"), collectionResultSlot(t, fn.Result, "pairs"), collectionResultSlot(t, fn.Result, "flags"), collectionResultSlot(t, fn.Result, "counts"), collectionResultSlot(t, fn.Result, "called"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(mapValueExpected(f, row[0], row[1], flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve value families: twelve full owning records, four dynamic rows, three fixed rows, six flags/eight counts and a callable result match handwritten Go; replacement/deletion, bulk length failure, duplicate keys, merge, entries/constructor roundtrips, defaults and independent updates", len(rows))
}
func testMapValueKeys(t *testing.T) {
	m := floatingClassificationModule(t, mapValueKeysSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, k := range collectionFixtures() {
		if k.name == "float32" || k.name == "float64" {
			continue
		}
		fmt.Fprintf(&h, "{const auto r=%s(seed,n);for(const auto& row:r.F3)WriteValues(row);for(const auto v:r.F2)std::cout<<v<<' ';for(const auto v:r.F1)std::cout<<v<<' ';for(const auto v:r.F0)WriteValue(v);}", symbols["Keys"+k.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := mapSnapshotInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, k := range collectionFixtures() {
			if k.name != "float32" && k.name != "float64" {
				want.WriteString(mapValueKeysExpected(k, row.seed, row.n))
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × all ten key families: complete array values and presence/counts match Go through entry constructors; distinct callable targets and nil fallback retain signed boundary arithmetic", len(rows))
}
