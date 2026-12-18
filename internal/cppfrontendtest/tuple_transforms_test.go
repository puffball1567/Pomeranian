package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTupleTransforms(t *testing.T) {
	m := standardTextModule(t, tupleTransformsFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("tuple transform transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, fn := range m.Functions {
		functions[fn.Name] = fn
	}
	var harness strings.Builder
	harness.WriteString(checkedFixedWriterCPP())
	harness.WriteString("\nint main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto r=%s(x,y);", functions["Run"+f.name].Symbol)
		for i := 0; i < 10; i++ {
			fmt.Fprintf(&harness, "WriteValue(r.F%d);", i)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			for _, v := range tupleTransformsOracle(f.values(row[0])[0], f.values(row[1])[0]) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve scalar families, ten complete tuple positions", len(rows))
}
func TestCPPFrontendTupleTransformsEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, tupleTransformsEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n=0;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", names["Observe"])
	var input, want strings.Builder
	for n := int64(-8); n <= 8; n++ {
		fmt.Fprintln(&input, n)
		fmt.Fprintf(&want, "12345678 %d %d 0 %d %d %d %d \n", n+1, n+1, n, n+1, n, n+2)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendTupleTransformsFreestanding(t *testing.T) {
	for _, budget := range []uint64{0, 1, 2} {
		cpp, err := generateCPPImport(t, tupleTransformsFreestanding, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: budget})
		if err == nil || len(cpp) != 0 {
			t.Fatal("tuple transform escaped record budget", budget)
		}
	}
	m := standardTextModule(t, map[string]string{"main.kirsrc": tupleTransformsFreestanding}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxRecordFields: 3})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" || m.Memory != "" {
		t.Fatal("invalid tuple transform core")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 1 })
}
