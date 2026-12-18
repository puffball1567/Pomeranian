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

func TestCPPFrontendTextUTF8Search(t *testing.T) {
	module := standardTextModule(t, utf8SearchFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	module, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(module)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("UTF-8 search KIR round trip", err)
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
  std::string value_hex, needle_hex;
  while (std::cin >> value_hex >> needle_hex) {
    const auto value = ReadText(value_hex);
    const auto needle = ReadText(needle_hex);
`)
	for _, fn := range module.Functions {
		if fn.Name != "MethodCase" && fn.Name != "ReferenceCase" {
			continue
		}
		fmt.Fprintf(&harness, "{const auto result=%s(value,needle);\n", fn.Symbol)
		for _, field := range []string{"firstOK", "first", "lastOK", "last"} {
			fmt.Fprintf(&harness, "WriteValue(result.%s);\n", collectionResultSlot(t, fn.Result, field))
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")

	rows := utf8SearchCases()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, collectionToken(row.value).token, collectionToken(row.needle).token)
		ok, first, last := goUTF8Search(row)
		status := collectionToken(ok).token
		for range 2 {
			fmt.Fprint(&want, status, " ", collectionToken(first).token, " ",
				status, " ", collectionToken(last).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d search rows across method and std/text surfaces", len(rows))
}

func TestCPPFrontendTextUTF8SearchEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, utf8SearchEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	text := func() string { trace = trace*10 + 1; return "A🐱B🐱" }
	needle := func() string { trace = trace*10 + 2; return "🐱" }
	_, first, _ := goUTF8Search(utf8SearchCase{text(), needle()})
	_, _, last := goUTF8Search(utf8SearchCase{text(), needle()})
	goUTF8Search(utf8SearchCase{text(), needle()})
	want := fmt.Sprintf("%d %d %d \n", trace, first, last)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), "", want,
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendTextUTF8SearchCLI(t *testing.T) {
	var out, diag bytes.Buffer
	args := []string{"-frontend", buildFrontend(t), "-executable", "../../examples/text-utf8-search.kirsrc"}
	if err := sourcecli.Run("pomeranian", args, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
