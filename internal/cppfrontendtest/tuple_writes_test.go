package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTupleWrites(t *testing.T) {
	module := standardTextModule(t, tupleWritesFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable tuple write transport", err)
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
		fmt.Fprintf(&harness, "{const auto r=%s(x,y);", functions["Run"+fixture.name].Symbol)
		for i := 0; i < 10; i++ {
			fmt.Fprintf(&harness, "WriteValue(r.F%d);", i)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, fixture := range collectionFixtures() {
			for _, v := range tupleWritesOracle(fixture.values(row[0])[0], fixture.values(row[1])[0]) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve scalar families; ten result positions per tuple", len(rows))
}

func TestCPPFrontendTupleWritesEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, tupleWritesEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n=0;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", names["Observe"])
	var input, want strings.Builder
	for n := int64(-8); n <= 8; n++ {
		fmt.Fprintln(&input, n)
		for _, v := range tupleWritesEffectsOracle(n) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

// The reference stages selectors and RHS values explicitly. Go's assignment
// operand order does not supply the language's source-first pattern semantics.
func tupleWritesEffectsOracle(n int64) []int64 {
	var trace int64
	mark := func(v int64) { trace = trace*10 + v }
	index := func(v int64) int { mark(v); return 0 }
	value := func(n, tag int64) int64 { mark(tag); return n }
	flag := func(tag int64) bool { mark(tag); return true }
	callback := func(tag int64) func(int64) int64 { mark(tag); return func(v int64) int64 { return v + 1 } }
	type row struct {
		number int64
		flag   bool
		values [1]int64
		call   func(int64) int64
	}
	rows := [1]row{{number: n, values: [1]int64{n}}}
	a := index(1)
	rhs := value(n+1, 2)
	rows[a].number = rhs
	a = index(3)
	b := index(4)
	rhs = value(2, 5)
	rows[a].values[b] += rhs
	a = index(6)
	if !rows[a].flag {
		rows[a].flag = flag(7)
	}
	a = index(8)
	if !rows[a].flag {
		rows[a].flag = flag(9)
	}
	a = index(1)
	if rows[a].flag {
		rows[a].flag = false
	}
	a = index(2)
	if rows[a].flag {
		rows[a].flag = flag(3)
	}
	a = index(4)
	if rows[a].call == nil {
		rows[a].call = callback(5)
	}
	a = index(6)
	if rows[a].call == nil {
		rows[a].call = callback(7)
	}
	saved := rows
	first, second := value(n+3, 1), value(n+4, 2)
	a = index(7)
	rows[a].number = first
	a = index(8)
	b = index(9)
	rows[a].values[b] = second
	observed := int64(0)
	if rows[0].flag {
		observed = 1
	}
	return []int64{trace, rows[0].number, rows[0].values[0], saved[0].number, saved[0].values[0], observed, rows[0].call(n)}
}

func TestCPPFrontendTupleWritesFreestanding(t *testing.T) {
	for _, budget := range []uint64{0, 1} {
		cpp, err := generateCPPImport(t, tupleWritesFreestanding, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: budget})
		if err == nil || len(cpp) != 0 {
			t.Fatal("tuple writes escaped field budget", budget)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": tupleWritesFreestanding}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2})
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
		t.Fatal("invalid tuple update core")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 1 })
}
