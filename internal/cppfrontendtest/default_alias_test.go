package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDefaultAliases(t *testing.T) {
	m := standardTextModule(t, defaultAliasFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable default-alias transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Matrix", func(t *testing.T) { testDefaultAliasMatrix(t, m, cpp) })
	t.Run("Effects", testDefaultAliasEffects)
	t.Run("Rejections", testDefaultAliasRejections)
	t.Run("CompilerMemory", testDefaultAliasCompilerMemory)
}

func testDefaultAliasMatrix(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, fn := range m.Functions {
		functions[fn.Name] = fn
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto result=%s(x,y);for(const auto& values:result.%s)WriteValues(values);for(const auto& row:result.%s)for(const auto& value:row)WriteValue(value);for(const auto& value:result.%s)WriteValue(value);}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "rows"), collectionResultSlot(t, fn.Result, "values"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			want.WriteString(defaultAliasExpected(f, row[0], row[1]))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if !t.Failed() {
		t.Logf("%d pairs × twelve types: five complete owning arrays, twelve complete fixed rows and four scalar values match handwritten Go through named/local/generic/default aliases, parentheses, modules, nested callbacks and independent changes; exact floating/string representations retained", len(rows))
	}
}
