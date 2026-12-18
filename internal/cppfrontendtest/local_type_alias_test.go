package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

func TestCPPFrontendLocalTypeAliases(t *testing.T) {
	if !t.Run("Rejections", testLocalAliasRejections) {
		return
	}
	ok := t.Run("Values", testLocalAliasValues)
	ok = t.Run("Numeric", func(t *testing.T) {
		checkScalarLoopDifferential(t, localAliasNumeric, func(n int64) int64 { return 2*int64(int8(n)) + int64(uint16(n)) + 17 })
	}) && ok
	ok = t.Run("Nominal", testLocalAliasNominal) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := localAliasCompilerInputs()
			checkFrontendCompilerMemoryCases(t, cases)
			t.Logf("%d accepted/rejected local alias compiler inputs", len(cases))
		})
	}
}

func testLocalAliasValues(t *testing.T) {
	m := standardTextModule(t, localAliasFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("local aliases changed normalized transport", err)
	}
	for _, name := range []string{"LocalElement", "LocalPair", "LocalHandler", "LocalTable", "LocalPacket", "LocalChecked"} {
		if bytes.Contains(data, []byte(name)) {
			t.Fatal("local type name leaked into KIR", name)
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
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString(nestedMapWriterCPP)
	h.WriteString("int main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);for(const auto& row:r.%s)WriteValues(row);for(const auto& table:r.%s)WriteLeaf(table);for(const auto v:r.%s)std::cout<<v<<' ';WriteValue(r.%s);}", fn.Symbol, collectionResultSlot(t, fn.Result, "rows"), collectionResultSlot(t, fn.Result, "tables"), collectionResultSlot(t, fn.Result, "flags"), collectionResultSlot(t, fn.Result, "value"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			a, b := f.values(row[0])[0], f.values(row[1])[0]
			for _, values := range [][]collectionValue{{a, b}, {b, b}, {a, b}, {a, b}} {
				writeCollection(&want, values)
			}
			for _, table := range []map[string]collectionValue{{"leaf": a}, {"leaf": b}, nil} {
				writeNestedMapLeaf(&want, table, checkedFixedDefault(a))
			}
			value := b
			if flag {
				value = a
			}
			fmt.Fprint(&want, "0 0 1 0 ", value.token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve value families: local generic element/pair/callback/Map/record aliases, nested shadowing, capture signatures, independent copies and module re-exports match handwritten Go; local names erase before KIR transport", len(rows))
}

func testLocalAliasNominal(t *testing.T) {
	m := floatingClassificationModule(t, localAliasNominal)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Run" {
			symbol = f.Symbol
		}
	}
	h := checkedFixedWriterCPP() + fmt.Sprintf("int main(){std::int64_t n;while(std::cin>>n){const auto r=%s(n);WriteValues(r.F0);WriteValue(r.F1);WriteValue(r.F2);std::cout<<'\\n';}}", symbol)
	var input, want strings.Builder
	for n := int64(-64); n < 64; n++ {
		fmt.Fprintln(&input, n)
		writeCollection(&want, []collectionValue{collectionToken(1.25), collectionToken(math.Copysign(0, -1))})
		fmt.Fprint(&want, collectionToken("before\x00🐱-012345678901234567890").token, " ", uint64(2*n+3), " \n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
