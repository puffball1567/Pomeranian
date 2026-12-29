package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicAlgorithms(t *testing.T) {
	// Stop before native work if the complete source/KIR batch does not validate.
	if !t.Run("Transport", testDynamicAlgorithmsTransport) {
		return
	}
	t.Run("Differential", testDynamicAlgorithmsDifferential)
	t.Run("Effects", testDynamicAlgorithmsEffects)
	t.Run("Modules", testDynamicAlgorithmsModules)
	t.Run("Library", testDynamicAlgorithmsLibrary)
	t.Run("Rejections", testDynamicAlgorithmsRejections)
	t.Run("CompilerMemory", testDynamicAlgorithmsCompilerMemory)
}

func testDynamicAlgorithmsTransport(t *testing.T) {
	m := floatingClassificationModule(t, dynamicAlgorithmsSource())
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

func testDynamicAlgorithmsDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicAlgorithmsSource())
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
#include <string_view>
template <typename T> static void WriteValue(T value){
 if constexpr(std::is_same_v<T,std::string>){constexpr std::string_view hex="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex.at(c>>4)<<hex.at(c&15);}
 else if constexpr(std::is_same_v<T,float>)std::cout<<std::bit_cast<std::uint32_t>(value);
 else if constexpr(std::is_same_v<T,double>)std::cout<<std::bit_cast<std::uint64_t>(value);
 else std::cout<<static_cast<std::uint64_t>(value);
 std::cout<<' ';
}
template <typename T> static void WriteValues(const std::vector<T>& values){std::cout<<values.size()<<' ';for(T value:values)WriteValue(value);}
int main(){std::uint64_t seed=0;std::uint32_t n=0;bool missing=false;while(std::cin>>seed>>n>>missing){
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto values=%s(seed,n);const auto needle=%s(seed,missing);WriteValues(%s(values,needle));WriteValues(%s(values));WriteValues(%s(values,needle));WriteValues(values);for(auto value:%s(values,needle))std::cout<<value<<' ';for(auto value:%s(values,needle))std::cout<<value<<' ';WriteValue(%s(values,needle));}\n", symbols["Make"+f.name], symbols["Needle"+f.name], symbols["Map"+f.name], symbols["Clone"+f.name], symbols["Text"+f.name], symbols["Pred"+f.name], symbols["Fold"+f.name], symbols["Last"+f.name])
	}
	fmt.Fprintf(&harness, "{const auto values=%s(seed,n);WriteValues(%s(values,!missing));WriteValues(%s(values,!missing));WriteValues(%s(values));}std::cout<<'\\n';}}\n", symbols["Makeint64"], symbols["Coalesced"], symbols["Selected"], symbols["Nested"])
	cpp = enumMapKeyChecked(append(cpp, []byte(harness.String())...))
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := genericLoopInputs()
	for _, row := range rows {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, flag)
		want.WriteString(dynamicAlgorithmsExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct inputs × 12 element families; four complete arrays and eight scalar results per family, plus three callback/capture arrays", len(rows))
}
