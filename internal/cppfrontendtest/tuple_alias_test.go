package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTupleAliasCLI(t *testing.T) {
	var output, diagnostic bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{
		"-frontend", buildFrontend(t), "-executable", "../../examples/tuple-aliases.kirsrc",
	}, nil, &output, &diagnostic)
	if err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(output.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}

func TestCPPFrontendTupleAliases(t *testing.T) {
	module := standardTextModule(t, tupleAliasFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("tuple alias transport is unstable", err)
	}
	for _, name := range []string{"Selectedint8", "PublicPairstring", "Rowsfloat64", "Handleruint32", "Observationint16", "LocalPair"} {
		if bytes.Contains(encoded, []byte(name)) {
			t.Fatal("tuple alias escaped KIR normalization", name)
		}
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, function := range module.Functions {
		functions[function.Name] = function
	}
	var harness strings.Builder
	harness.WriteString(checkedFixedWriterCPP())
	harness.WriteString(mapBulkWriterCPP)
	harness.WriteString(`
template<typename Pair> static void WritePair(const Pair& pair){WriteValue(pair.F0);WriteValue(pair.F1);}
template<typename Pairs> static void WritePairs(const Pairs& pairs){std::cout<<pairs.size()<<' ';for(const auto& pair:pairs)WritePair(pair);}
int main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y){
`)
	for _, fixture := range collectionFixtures() {
		function := functions["Run"+fixture.name]
		fmt.Fprintf(&harness, "{const auto result=%s(x,y);", function.Symbol)
		for _, field := range []string{"pair", "saved", "changed", "called", "nested", "local", "table"} {
			slot := collectionResultSlot(t, function.Result, field)
			switch field {
			case "pair", "called":
				fmt.Fprintf(&harness, "WritePair(result.%s);", slot)
			case "saved", "changed":
				fmt.Fprintf(&harness, "WritePairs(result.%s);", slot)
			case "nested":
				fmt.Fprintf(&harness, "WritePair(result.%s.F0);WriteValues(result.%s.F1.F0);", slot, slot)
			case "local":
				fmt.Fprintf(&harness, "WriteValue(result.%s.F0);WriteValue(result.%s.F1);", slot, slot)
			case "table":
				fmt.Fprintf(&harness, "WriteMap(result.%s);", slot)
			}
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	rows := nestedStorageInputs()
	var input, want strings.Builder
	writePair := func(label string, value collectionValue) {
		fmt.Fprint(&want, collectionToken(label).token, " ", value.token, " ")
	}
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, fixture := range collectionFixtures() {
			a, b := fixture.values(row[0])[0], fixture.values(row[1])[0]
			writePair("first", a)
			fmt.Fprint(&want, "2 ")
			writePair("first", a)
			writePair("second", b)
			fmt.Fprint(&want, "2 ")
			writePair("changed", b)
			writePair("second", b)
			writePair("call", b)
			writePair("first", a)
			fmt.Fprint(&want, "2 ", a.token, " ", b.token, " ", a.token, " ", b.token, " ")
			writeMapBulk(&want, map[any]collectionValue{"first": a, "second": b})
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve scalar families, complete tuple/array/Map results with normalized aliases", len(rows))
}

func TestCPPFrontendTupleAliasEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, tupleAliasEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n=0;while(std::cin>>n){for(auto value:%s(n))std::cout<<value<<' ';std::cout<<'\\n';}}", names["Observe"])
	var input, want strings.Builder
	for n := int64(-8); n <= 8; n++ {
		positive := 0
		if n >= 0 {
			positive = 1
		}
		fmt.Fprintln(&input, n)
		fmt.Fprintf(&want, "123 %d %d %d 1 \n", n, positive, n+n)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendTupleAliasFreestanding(t *testing.T) {
	for _, limit := range []uint64{0, 1} {
		cpp, err := generateCPPImport(t, tupleAliasFreestanding, sourcecompiler.Options{
			Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: limit,
		})
		if err == nil || len(cpp) != 0 {
			t.Fatal("tuple alias bypassed freestanding record field budget", limit)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": tupleAliasFreestanding}, "main.kirsrc", sourcecompiler.Options{
		Freestanding: true, FreestandingMaxRecordFields: 2,
	})
	if module.Memory != "" {
		t.Fatal("scalar tuple aliases selected hosted memory")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, function := range module.Functions {
		if function.Name == "Evaluate" {
			symbol = function.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing freestanding tuple function")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 1 })
}
