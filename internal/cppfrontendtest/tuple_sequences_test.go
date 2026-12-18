package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"reflect"
	"strings"
	"testing"
)

// Copies and iteration use independent Go arrays/slices. Checked indexing is
// modeled with a bounds test, including relative negative positions.
func tupleSequencesOracle(a, b collectionValue, index uint64) ([]collectionValue, bool, collectionValue) {
	pair := [2]collectionValue{a, b}
	before := pair
	after := before
	after[0] = b
	var walked []collectionValue
	for _, item := range pair {
		walked = append(walked, item)
	}
	pair[0] = b
	values := append([]collectionValue{}, before[:]...)
	values = append(values, after[:]...)
	values = append(values, walked...)
	value := collectionToken(reflect.Zero(reflect.TypeOf(a.value)).Interface())
	position := sequenceReferencePosition("int64", index, len(before), true)
	if position >= 0 {
		value = before[position]
	}
	return values, position >= 0, value
}

func TestCPPFrontendTupleSequences(t *testing.T) {
	module := standardTextModule(t, tupleSequencesFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("tuple sequence transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, fn := range module.Functions {
		functions[fn.Name] = fn
	}
	var harness strings.Builder
	harness.WriteString(checkedFixedWriterCPP())
	harness.WriteString("\nint main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y){")
	for _, fixture := range collectionFixtures() {
		fn := functions["Run"+fixture.name]
		fmt.Fprintf(&harness, "{const auto r=%s(x,y);", fn.Symbol)
		for _, field := range []string{"before", "after", "walked"} {
			fmt.Fprintf(&harness, "WriteValues(r.%s);", collectionResultSlot(t, fn.Result, field))
		}
		slot := collectionResultSlot(t, fn.Result, "checked")
		fmt.Fprintf(&harness, "WriteValue(r.%s.F0);WriteValue(r.%s.F1);", slot, slot)
		fmt.Fprintf(&harness, "WriteValues(r.%s);}", collectionResultSlot(t, fn.Result, "lengths"))
	}
	harness.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, fixture := range collectionFixtures() {
			values, ok, value := tupleSequencesOracle(fixture.values(row[0])[0], fixture.values(row[1])[0], row[1])
			for i := 0; i < 3; i++ {
				fmt.Fprint(&want, "2 ")
				for _, v := range values[i*2 : i*2+2] {
					fmt.Fprint(&want, v.token, " ")
				}
			}
			fmt.Fprint(&want, collectionToken(ok).token, " ", value.token, " 3 2 2 2 ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve scalar families; arrays, iteration snapshots, relative access and lengths", len(rows))
}
func TestCPPFrontendTupleSequencesEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, tupleSequencesEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n=0;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", names["Observe"])
	var input, want strings.Builder
	for n := int64(-8); n <= 8; n++ {
		fmt.Fprintln(&input, n)
		fmt.Fprintf(&want, "1234567 2 0 %d %d %d 1 %d 0 \n", n, n+1, n+n+1, n+1)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendTupleSequencesFreestanding(t *testing.T) {
	for _, budget := range []uint64{0, 1} {
		cpp, err := generateCPPImport(t, tupleSequencesFreestanding, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: budget})
		if err == nil || len(cpp) != 0 {
			t.Fatal("tuple sequence escaped record budget", budget)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": tupleSequencesFreestanding}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" || module.Memory != "" {
		t.Fatal("invalid nonallocating tuple sequence core")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 1 })
}
