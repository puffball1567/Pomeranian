package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicIterationDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicIterationSource())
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
int main(){std::uint64_t seed;std::uint32_t n;std::int64_t start,end;bool missing;while(std::cin>>seed>>n>>start>>end>>missing){
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto values=%s(seed,n);const auto needle=%s(seed,missing);", symbols["Make"+f.name], symbols["Needle"+f.name])
		fmt.Fprintf(&harness, "WriteValues(%s(values));WriteValues(%s(values,needle));WriteValues(%s(values,needle));WriteValues(%s(values));WriteValues(%s(values));WriteValues(%s(values,needle));WriteValues(values);%s<%s>(values);}\n", symbols["Copy"+f.name], symbols["Entries"+f.name], symbols["Snapshot"+f.name], symbols["First"+f.name], symbols["Nested"+f.name], symbols["Combined"+f.name], symbols["UnusedConcat"], f.cpp)
	}
	fmt.Fprintf(&harness, "std::cout<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s().size()<<'\\n';}}\n", symbols["ConcatOrder"], symbols["RangeOnce"], symbols["Wide"], symbols["LiteralConcat"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := collectionInputs()
	for _, row := range rows {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, row.start, row.end, flag)
		want.WriteString(dynamicIterationExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input rows × 12 concrete element types: seven complete array observations and four shared control results per active mode", len(rows))
}
