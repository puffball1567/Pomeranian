package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericArrows(t *testing.T) {
	m := standardTextModule(t, genericArrowsFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable lexical-arrow transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Matrix", func(t *testing.T) { testGenericArrowsMatrix(t, m, cpp) })
	t.Run("Effects", testGenericArrowsEffects)
	t.Run("Rejections", testGenericArrowsRejections)
	t.Run("CompilerMemory", testGenericArrowsCompilerMemory)
}

func testGenericArrowsMatrix(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, fn := range m.Functions {
		functions[fn.Name] = fn
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y,mask;int flag;while(std::cin>>x>>y>>mask>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto result=%s(x,y,mask,flag!=0);for(const auto& values:result.%s)WriteValues(values);for(const auto& v:result.%s)WriteValue(v);for(const auto& v:result.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "fixed"), collectionResultSlot(t, fn.Result, "scalars"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		mask, flag := uint64(i%16), i%3 == 0
		fmt.Fprintln(&input, row[0], row[1], mask, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(genericArrowsExpected(f, row[0], row[1], mask, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if t.Failed() {
		return
	}
	t.Logf("%d pairs × twelve types: ten complete owning arrays, one complete fixed array and five scalar observations match handwritten Go; lexical generic captures, aliases, defaults, nested calls, fallback/conditional callbacks and fixed/dynamic flatMap retain exact floating/string bits", len(rows))
}
