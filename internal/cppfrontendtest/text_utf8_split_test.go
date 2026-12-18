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

func TestCPPFrontendTextUTF8Split(t *testing.T) {
	module := standardTextModule(t, utf8SplitFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("UTF-8 split KIR round trip", err)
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
  std::string text_hex, separator_hex;
  std::int64_t limit = 0;
  while (std::cin >> text_hex >> separator_hex >> limit) {
    const auto text = ReadText(text_hex);
    const auto separator = ReadText(separator_hex);
`)
	for _, fn := range module.Functions {
		if fn.Name != "MethodCase" && fn.Name != "ReferenceCase" {
			continue
		}
		fmt.Fprintf(&harness, "{const auto result=%s(text,separator,limit);\n", fn.Symbol)
		for _, field := range []string{"all", "limited"} {
			slot := collectionResultSlot(t, fn.Result, field)
			fmt.Fprintf(&harness, "WriteValue(result.%s.F0); WriteValues(result.%s.F1);\n", slot, slot)
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")

	rows := utf8SplitCases()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, collectionToken(row.text).token, collectionToken(row.separator).token, row.limit)
		ok, all, limited := goUTF8Split(row)
		for range 2 {
			for _, fields := range [][]string{all, limited} {
				fmt.Fprint(&want, collectionToken(ok).token, " ", len(fields), " ")
				for _, field := range fields {
					fmt.Fprint(&want, collectionToken(field).token, " ")
				}
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d split rows across method and std/text surfaces", len(rows))
}

func TestCPPFrontendTextUTF8SplitEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, utf8SplitEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	text := func() string { mark(1); return "A🐱B" }
	sep := func() string { mark(2); return "" }
	limit := func() int64 { mark(3); return 2 }
	_, _, fields := goUTF8Split(utf8SplitCase{text(), sep(), limit()})
	goUTF8Split(utf8SplitCase{text(), sep(), limit()})
	want := fmt.Sprintf("%d %d %d \n", trace, len(fields), len(fields[1]))
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), "", want,
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendTextUTF8SplitCLI(t *testing.T) {
	var out, diag bytes.Buffer
	args := []string{"-frontend", buildFrontend(t), "-executable", "../../examples/text-utf8-split.kirsrc"}
	if err := sourcecli.Run("pomeranian", args, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
