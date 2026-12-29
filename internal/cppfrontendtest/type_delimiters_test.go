package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendTypeDelimiters(t *testing.T) {
	if !t.Run("TokenOperators", testTypeDelimiterTokenOperators) || !t.Run("Transport", testTypeDelimiterTransport) || !t.Run("Rejections", testTypeDelimiterRejections) {
		return
	}
	ok := t.Run("Native", testTypeDelimiterNative)
	ok = t.Run("OperatorMatrix", testTypeDelimiterOperatorMatrix) && ok
	ok = t.Run("Modules", testTypeDelimiterModules) && ok
	ok = t.Run("Freestanding", testTypeDelimiterFreestanding) && ok
	if ok {
		t.Run("CompilerMemory", testTypeDelimiterCompilerMemory)
	}
}

func testTypeDelimiterTokenOperators(t *testing.T) {
	const cpp = `// @koichiro
#include "operators.cpp"
#include <iostream>
#include <limits>
int main(){using source_frontend::Token;using source_frontend::value_operator;
 const auto show=[](const std::vector<Token>& input,std::size_t at){const auto op=value_operator(input,at);std::cout<<op.text<<':'<<op.tokens<<';';};
 show({},0);show({{">",0}},0);show({{">",0},{"=",1}},0);show({{">",0},{">",1}},0);show({{">",0},{">",1},{"=",2}},0);
 show({{">",0},{"=",2}},0);show({{">",0},{">",2}},0);show({{">",0},{">",1},{"=",3}},0);
 show({{">",0},{"=",1,true}},0);show({{">",0},{">",0},{"=",0}},0);show({{">",0},{"=>",1}},0);
 show({{">>=",0}},0);show({{">",std::numeric_limits<std::size_t>::max()},{"=",0}},0);show({{">",0}},1);
 std::cout<<'\n';}
`
	checkMapNativeModes(t, []byte(cpp), "", ":0;>:1;>=:2;>>:2;>>=:3;>:1;>:1;>>:2;>:1;>:1;>:1;>>=:1;>:1;:0;\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I../../frontend/cpp")
}

func testTypeDelimiterTransport(t *testing.T) {
	var compact []byte
	for _, gap := range []string{"", " ", "/*boundary*/", "\n"} {
		m := floatingClassificationModule(t, typeDelimitersSource(gap))
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if compact == nil {
			compact = data
		} else if !bytes.Equal(compact, data) {
			t.Fatal("type boundary trivia changed KIR", gap)
		}
		decoded, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	floatingClassificationModule(t, typeDelimiterOperatorsSource())
	t.Log("compact, spaced, comment-separated and newline-separated type boundaries produce identical checked KIR")
}

func testTypeDelimiterNative(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, typeDelimitersSource(""))
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){")
	for _, name := range []string{"Arrays", "Maps", "Owners", "Shared", "Classes", "Extents", "Strings"} {
		fmt.Fprintf(&harness, "std::cout<<%s(n)<<' ';", symbols[name])
	}
	fmt.Fprintf(&harness, "std::cout<<%s(n)<<'\\n';}}\n", symbols["Guards"])
	cpp = append(cpp, []byte(harness.String())...)
	var input, want strings.Builder
	rows := []int64{-9223372036854775808, 9223372036854775807}
	for n := int64(-40); n <= 40; n++ {
		rows = append(rows, n)
	}
	for _, n := range rows {
		fmt.Fprintln(&input, n)
		for _, value := range typeDelimitersExpected(n) {
			fmt.Fprint(&want, value, " ")
		}
		trace := 135
		if n < 0 {
			trace = 246
		}
		fmt.Fprintln(&want, trace)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct int64 inputs × eight observations: compact arrays/maps/owner/reference/shared/weak types, nested explicit type arguments, arrows, class lowering, constant extents, strings/template interpolation and guarded comparisons", len(rows))
}

func testTypeDelimiterOperatorMatrix(t *testing.T) {
	m := floatingClassificationModule(t, typeDelimiterOperatorsSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, ok := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	if !ok {
		t.Fatal("writer missing")
	}
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString("int main(){std::uint64_t seed=0;unsigned count32=0,count64=0;while(std::cin>>seed>>count32>>count64){")
	for _, p := range collectionFixtures()[:8] {
		f := functions["Shift"+p.name]
		count := "count32"
		if strings.HasSuffix(p.name, "64") {
			count = "count64"
		}
		fmt.Fprintf(&harness, "{const auto value=%s(seed,static_cast<std::uint8_t>(%s));", f.Symbol, count)
		for _, field := range []string{"scalar", "element", "field", "nested", "binary", "comparison", "precedence"} {
			index, _, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			fmt.Fprintf(&harness, "WriteValue(value.F%d);", index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	var input strings.Builder
	for _, row := range typeDelimiterOperatorInputs() {
		// The precedence probe shifts by count+1. Keep both counts below
		// the width of their respective promoted left operands.
		fmt.Fprintln(&input, row.seed, row.count%31, row.count%63)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, "testdata/type_delimiter_shifts_reference.cpp", reference)
	want := runBinaryConsoleFixture(t, reference, strings.NewReader(input.String()), nil)
	checkMapNativeModes(t, cpp, input.String(), string(want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("256 input tuples × eight integer types × seven C++ observations, including shift counts at the promoted width boundary")
}

func testTypeDelimiterFreestanding(t *testing.T) {
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true}, strings.NewReader(typeDelimiterFreestandingSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatal("unexpected hosted requirement", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(seed int64) int64 {
		value := seed
		value >>= 1
		if value < 0 {
			value = ^value
		}
		return value + 4
	})
}
