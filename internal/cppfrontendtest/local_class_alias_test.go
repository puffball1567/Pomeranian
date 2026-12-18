package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendLocalClassAliases(t *testing.T) {
	if !t.Run("Rejections", testLocalClassAliasRejections) {
		return
	}
	if !t.Run("Values", testLocalClassAliasValues) {
		return
	}
	t.Run("Syntax", func(t *testing.T) {
		checkScalarLoopDifferential(t, localClassAliasSyntax, localClassAliasOracle)
	})
	t.Run("Effects", testLocalClassAliasEffects)
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := localClassAliasCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d accepted/rejected local class qualifier compiler inputs", len(cases))
	})
}

func testLocalClassAliasValues(t *testing.T) {
	m := floatingClassificationModule(t, localClassAliasSource())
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
		t.Fatal("unstable local class alias transport", err)
	}
	for _, marker := range []string{"class-static-reference", "class:", "Again", "Local"} {
		if bytes.Contains(data, []byte(marker)) {
			t.Fatal("source-only class qualifier leaked", marker)
		}
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var harness, input, want strings.Builder
	harness.WriteString(checkedFixedWriterCPP())
	harness.WriteString(nestedMapWriterCPP)
	harness.WriteString("int main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, fixture := range collectionFixtures() {
		f := functions["Run"+fixture.name]
		fmt.Fprintf(&harness, "{const auto r=%s(x,y);WriteValues(r.%s);for(const auto& row:r.%s)WriteValues(row);for(const auto& table:r.%s)WriteLeaf(table);WriteValues(r.%s);WriteValues(r.%s);}", f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "rows"), collectionResultSlot(t, f.Result, "tables"), collectionResultSlot(t, f.Result, "pair"), collectionResultSlot(t, f.Result, "counts"))
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, fixture := range collectionFixtures() {
			a, b := fixture.values(row[0])[0], fixture.values(row[1])[0]
			writeCollection(&want, []collectionValue{a, b, b, a})
			writeCollection(&want, []collectionValue{a, b})
			writeCollection(&want, []collectionValue{b, b})
			for _, value := range []collectionValue{a, b} {
				writeNestedMapLeaf(&want, map[string]collectionValue{"leaf": value}, checkedFixedDefault(value))
			}
			writeCollection(&want, []collectionValue{a, b})
			writeCollection(&want, []collectionValue{collectionToken(int64(2)), collectionToken(int64(3)), collectionToken(int64(2))})
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve value families: local alias factories/getters/constants, bound-free callbacks, nested scope restoration and independent class/array/Map copies match handwritten Go", len(rows))
}
