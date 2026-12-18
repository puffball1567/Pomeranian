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

func TestCPPFrontendTextUTF8Replace(t *testing.T) {
	module := standardTextModule(t, utf8ReplaceFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	module, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := kir.Encode(module)
	if err != nil || !bytes.Equal(data, encoded) {
		t.Fatal("UTF-8 replacement KIR round trip", err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(utf8HexReaderCPP)
	harness.WriteString(`
int main() {
  std::string text_hex, needle_hex, replacement_hex;
  while (std::cin >> text_hex >> needle_hex >> replacement_hex) {
    const auto text = ReadText(text_hex);
    const auto needle = ReadText(needle_hex);
    const auto replacement = ReadText(replacement_hex);
`)
	for _, fn := range module.Functions {
		if fn.Name != "MethodCase" && fn.Name != "ReferenceCase" {
			continue
		}
		fmt.Fprintf(&harness, "{const auto result=%s(text,needle,replacement);\n", fn.Symbol)
		for _, field := range []string{"first", "all"} {
			slot := collectionResultSlot(t, fn.Result, field)
			fmt.Fprintf(&harness, "WriteValue(result.%s.F0); WriteValue(result.%s.F1);\n", slot, slot)
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	rows := utf8ReplaceCases()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, collectionToken(row.text).token, collectionToken(row.needle).token, collectionToken(row.replacement).token)
		ok, first, all := goUTF8Replace(row)
		for range 2 {
			fmt.Fprint(&want, collectionToken(ok).token, " ", collectionToken(first).token, " ",
				collectionToken(ok).token, " ", collectionToken(all).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d replacement rows across method and std/text surfaces", len(rows))
}

func TestCPPFrontendTextUTF8ReplaceEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, utf8ReplaceEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	text := func() string { mark(1); return "A🐱B🐱" }
	needle := func() string { mark(2); return "🐱" }
	replacement := func() string { mark(3); return "猫" }
	_, first, _ := goUTF8Replace(utf8ReplaceCase{text(), needle(), replacement()})
	_, _, all := goUTF8Replace(utf8ReplaceCase{text(), needle(), replacement()})
	goUTF8Replace(utf8ReplaceCase{text(), needle(), replacement()})
	want := fmt.Sprintf("%d %d %d \n", trace, len(first), len(all))
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), "", want,
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendTextUTF8ReplaceCLI(t *testing.T) {
	var out, diag bytes.Buffer
	args := []string{"-frontend", buildFrontend(t), "-executable", "../../examples/text-utf8-replace.kirsrc"}
	if err := sourcecli.Run("pomeranian", args, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
