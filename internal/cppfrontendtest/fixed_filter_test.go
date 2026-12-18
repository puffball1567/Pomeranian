package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendFixedFilter(t *testing.T) {
	t.Run("Matrix", testFixedFilterMatrix)
	t.Run("Composition", testFixedFilterComposition)
	t.Run("Effects", testFixedFilterEffects)
	t.Run("Rejections", testFixedFilterRejections)
	t.Run("CompilerMemory", testFixedFilterCompilerMemory)
}

func testFixedFilterMatrix(t *testing.T) {
	m := standardTextModule(t, fixedFilterFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable fixed filter transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y,mask;int flag;while(std::cin>>x>>y>>mask>>flag){")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&h, "for(const auto& values:%s(x,y,mask,flag!=0))WriteValues(values);", symbols["Run"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		mask, flag := uint64(i%16), i%3 == 0
		fmt.Fprintln(&input, row[0], row[1], mask, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(fixedFilterExpected(f, row[0], row[1], mask, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve types: ten complete arrays match handwritten Go, including indexed/captured predicates, empty/singleton inputs, null fallbacks, nested filters and independent changed values; floating bits and all string bytes retained", len(rows))
}
