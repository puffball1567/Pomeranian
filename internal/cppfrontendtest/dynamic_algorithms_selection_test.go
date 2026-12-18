package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicSelection(t *testing.T) {
	if !t.Run("Transport", testDynamicSelectionTransport) {
		return
	}
	t.Run("Differential", testDynamicSelectionDifferential)
	t.Run("Effects", testDynamicSelectionEffects)
	t.Run("Modules", testDynamicSelectionModules)
	t.Run("Library", testDynamicSelectionLibrary)
	t.Run("Rejections", testDynamicSelectionRejections)
	t.Run("CompilerMemory", testDynamicSelectionCompilerMemory)
}

func testDynamicSelectionTransport(t *testing.T) {
	m := floatingClassificationModule(t, dynamicSelectionSource())
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}

func testDynamicSelectionDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicSelectionSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString(`
#include <iostream>
template <typename T> static void WriteValue(T value){
 if constexpr(std::is_same_v<T,std::string>){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex[c>>4]<<hex[c&15];}
 else if constexpr(std::is_same_v<T,float>)std::cout<<std::bit_cast<std::uint32_t>(value);
 else if constexpr(std::is_same_v<T,double>)std::cout<<std::bit_cast<std::uint64_t>(value);
 else std::cout<<static_cast<std::uint64_t>(value);
 std::cout<<' ';
}
template <typename T> static void WriteValues(const std::vector<T>& values){std::cout<<values.size()<<' ';for(T value:values)WriteValue(value);}
template <typename T> static void WriteFound(const T& value){std::cout<<value.F0<<' ';WriteValue(value.F1);}
int main(){std::uint64_t seed;std::uint32_t n;bool missing;while(std::cin>>seed>>n>>missing){
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto values=%s(seed,n);const auto needle=%s(seed,missing);WriteValues(%s(values,needle));WriteValues(%s(values));WriteValues(%s(values));WriteValues(values);WriteFound(%s(values,needle));WriteFound(%s(values,needle));WriteValue(%s(values,needle));WriteValue(%s(values,needle));WriteFound(%s(values));WriteFound(%s(values));WriteValue(%s(values));}\n", symbols["Make"+f.name], symbols["Needle"+f.name], symbols["Filter"+f.name], symbols["All"+f.name], symbols["None"+f.name], symbols["First"+f.name], symbols["Last"+f.name], symbols["FirstOr"+f.name], symbols["LastOr"+f.name], symbols["PlainFirst"+f.name], symbols["PlainLast"+f.name], symbols["Literal"+f.name])
	}
	fmt.Fprintf(&harness, "{const auto values=%s(seed,n);WriteValues(%s(values,!missing));WriteValues(%s(values));}std::cout<<'\\n';}}\n", symbols["Makeint64"], symbols["Maybe"], symbols["NestedSelection"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := genericLoopInputs()
	for _, row := range rows {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, flag)
		want.WriteString(dynamicSelectionExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct inputs × 12 types: four complete arrays, four checked found/missing records and three value fallbacks per type, plus two captured/fallback arrays", len(rows))
}
