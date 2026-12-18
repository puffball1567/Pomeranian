package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericLoopDifferential(t *testing.T) {
	m := floatingClassificationModule(t, genericLoopSource())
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
int main(){std::uint64_t seed;std::uint32_t n;bool missing;while(std::cin>>seed>>n>>missing){
`)
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto values=%s(seed,n);const auto needle=%s(seed,missing);", symbols["Make"+f.name], symbols["Needle"+f.name])
		fmt.Fprintf(&harness, "WriteValues(%s(values));WriteValues(%s(values,needle));WriteValues(%s(values,needle));WriteValues(%s(values));WriteValues(%s(values));WriteValues(values);std::cout<<%s(values,needle)<<' ';WriteValue(%s(values,needle));", symbols["Relay"], symbols["Entries"], symbols["Snapshot"], symbols["First"], symbols["Nested"], symbols["Count"], symbols["FirstOr"])
		if i < 8 {
			kind := "Signed"
			if i >= 4 {
				kind = "Unsigned"
			}
			fmt.Fprintf(&harness, "WriteValue(%s(values,static_cast<%s>(seed)));WriteValue(%s(values,static_cast<%s>(seed)));WriteValue(%s(values,static_cast<%s>(seed)));WriteValue(%s(std::array<%s,2>{static_cast<%s>(seed),needle},static_cast<%s>(seed)));", symbols["SumWhile"], f.cpp, symbols["SumFor"], f.cpp, symbols[kind], f.cpp, symbols["SumFixed"], f.cpp, f.cpp, f.cpp)
		}
		if f.name == "string" {
			fmt.Fprintf(&harness, "std::cout<<%s(%s(seed,1)[0],needle)<<' ';", symbols["TextShapes"], symbols["Make"+f.name])
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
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
		want.WriteString(genericLoopExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct inputs × 12 comparable types; 8 integer widths × 4 generic summations; byte-exact string aggregates", len(rows))
}
