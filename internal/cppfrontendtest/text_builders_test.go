package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTextBuilders(t *testing.T) {
	if !t.Run("Transport", testTextBuilderTransport) || !t.Run("Rejections", testTextBuilderRejections) {
		return
	}
	ok := t.Run("Matrix", testTextBuilderMatrix)
	ok = t.Run("Assignments", testStringBuilderAssignments) && ok
	ok = t.Run("Composition", testTextBuilderComposition) && ok
	ok = t.Run("Library", testTextBuilderLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testTextBuilderCompilerMemory)
	}
}

func testTextBuilderTransport(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": textBuildersSource}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("builder transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"return kir_text_ascii_case(std::move(", "return kir_text_join(", "text.reserve(size);", "text.append(separator);", "text.append(part);"} {
		if !strings.Contains(string(cpp), want) {
			t.Errorf("missing shared text lowering %q", want)
		}
	}
	floatingClassificationModule(t, stringBuilderSource)
	textBuilderCompositionCPP(t)
	textBuilderLibrary(t)
	for i, c := range textBuilderCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid valid scaffold", i, err, diag)
		}
	}
}

func testTextBuilderMatrix(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": textBuildersSource}, "main.kirsrc", sourcecompiler.Options{})
	var target kir.Function
	for _, f := range m.Functions {
		if f.Name == "TextBuild" {
			target = f
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString("#include <vector>\n#include <bit>\n#include <type_traits>\n")
	harness.WriteString(writer)
	harness.WriteString(textBuilderHexCPP)
	fmt.Fprintf(&harness, "int main(){std::string a,b;while(std::cin>>a>>b){const auto row=%s(InputHex(a),InputHex(b));", target.Symbol)
	for _, field := range textBuilderFields {
		index, _, ok := kir.RecordFieldInfo(target.Result, field)
		if !ok {
			t.Fatal(field)
		}
		fmt.Fprintf(&harness, "WriteValue(row.F%d);", index)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range builderInputs() {
		fmt.Fprintln(&input, collectionToken(row.value).token, collectionToken(row.separator).token)
		want.WriteString(textBuilderExpected(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × nine full byte strings; join/default separators, ASCII-only case mapping, round trips and original values match handwritten Go", len(builderInputs()))
}

func testStringBuilderAssignments(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, stringBuilderSource)
	m := floatingClassificationModule(t, stringBuilderSource)
	var result kir.Type
	for _, f := range m.Functions {
		if f.Name == "Builders" {
			result = f.Result
		}
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString("#include <vector>\n#include <bit>\n#include <type_traits>\n")
	harness.WriteString(writer)
	harness.WriteString(textBuilderHexCPP)
	fmt.Fprintf(&harness, "int main(){std::string a,b;while(std::cin>>a>>b){const auto row=%s(InputHex(a),InputHex(b));", symbols["Builders"])
	fields := []string{"original", "fast", "self", "sliced", "called", "loop", "inner", "final", "trace"}
	for _, field := range fields {
		index, _, ok := kir.RecordFieldInfo(result, field)
		if !ok {
			t.Fatal(field)
		}
		fmt.Fprintf(&harness, "WriteValue(row.F%d);", index)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range builderInputs() {
		fmt.Fprintln(&input, collectionToken(row.value).token, collectionToken(row.separator).token)
		fast := row.value + row.separator
		self := fast + fast
		sliced := self + self
		values := []string{row.value, fast, self, sliced, sliced + row.separator + "!", strings.Repeat(row.separator, 5), "inner" + row.separator, fast}
		for _, v := range values {
			fmt.Fprint(&want, collectionToken(v).token, " ")
		}
		fmt.Fprintln(&want, "7 ")
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
