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

func TestCPPFrontendTextUTF8Access(t *testing.T) {
	m := standardTextModule(t, utf8AccessFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("UTF-8 access KIR round trip", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}

	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(utf8HexReaderCPP)
	harness.WriteString(`
int main() {
  std::string hex;
  std::int64_t index=0, start=0, end=0;
  while (std::cin >> hex >> index >> start >> end) {
    const auto text = ReadText(hex);
`)
	for _, fn := range m.Functions {
		if fn.Name != "MethodCase" && fn.Name != "ReferenceCase" {
			continue
		}
		fmt.Fprintf(&harness, "{const auto result=%s(text,index,start,end);\n", fn.Symbol)
		for _, field := range []string{"atOK", "point", "sliceOK", "text"} {
			fmt.Fprintf(&harness, "WriteValue(result.%s);\n", collectionResultSlot(t, fn.Result, field))
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")

	rows := utf8AccessCases()
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, collectionToken(row.text).token, row.index, row.start, row.end)
		atOK, point, sliceOK, part := goUTF8Access(row)
		for range 2 {
			fmt.Fprint(&want, collectionToken(atOK).token, " ", point, " ",
				collectionToken(sliceOK).token, " ", collectionToken(part).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows across method and std/text surfaces, with complete scalar and byte results", len(rows))
}

func TestCPPFrontendTextUTF8AccessEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, utf8AccessEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	text := func() string { mark(1); return "A🐱" }
	start := func() int64 { mark(2); return 0 }
	end := func() int64 { mark(3); return 2 }
	index := func() int64 { mark(4); return 1 }
	_, _, _, part := goUTF8Access(utf8AccessCase{text(), -1, start(), end()})
	_, point, _, _ := goUTF8Access(utf8AccessCase{text(), index(), 0, 0})
	goUTF8Access(utf8AccessCase{text(), -1, start(), end()})
	want := fmt.Sprintf("%d 1 %d 1 %d \n", trace, len(part), point)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), "", want,
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendTextUTF8AccessCLI(t *testing.T) {
	var out, diag bytes.Buffer
	args := []string{"-frontend", buildFrontend(t), "-executable", "../../examples/text-utf8-access.kirsrc"}
	if err := sourcecli.Run("pomeranian", args, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
