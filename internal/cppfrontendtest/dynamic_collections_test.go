package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicCollectionsDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicCollectionSource())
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
template <typename T> static void WriteValue(T value) {
 if constexpr(std::is_same_v<T,std::string>) {constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex[c>>4]<<hex[c&15];}
 else if constexpr(std::is_same_v<T,float>)std::cout<<std::bit_cast<std::uint32_t>(value);
 else if constexpr(std::is_same_v<T,double>)std::cout<<std::bit_cast<std::uint64_t>(value);
 else std::cout<<static_cast<std::uint64_t>(value);
 std::cout<<' ';
}
template <typename T> static void WriteValues(const std::vector<T>& values){std::cout<<values.size()<<' ';for(T value:values)WriteValue(value);}
`)
	fmt.Fprintf(&harness, `template <typename T> static void Run(const std::vector<T>& values,T needle,std::int64_t start,std::int64_t end){
 const auto reversed=%s<T>(values);const auto part=%s<T>(values,start,end);const auto clone=%s<T>(values);
 const auto rest=%s<T>(values,start);const auto changed=%s<T>(values,needle);const auto found=%s<T>(values,needle,start);
 %s<T>(values,needle);
 WriteValues(values);WriteValues(reversed);WriteValues(part);WriteValues(clone);WriteValues(rest);WriteValues(changed);WriteValues(values);
 std::cout<<%s<T>(values)<<' ';for(auto index:found)std::cout<<index<<' ';
}
int main(){std::uint64_t seed;std::uint32_t n;std::int64_t start,end;bool missing;while(std::cin>>seed>>n>>start>>end>>missing){
`, symbols["Reverse"], symbols["Part"], symbols["Clone"], symbols["Rest"], symbols["Changed"], symbols["Find"], symbols["Discard"], symbols["Length"])
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "Run<%s>(%s(seed,n),%s(seed,missing),start,end);\n", f.cpp, symbols["Make"+f.name], symbols["Needle"+f.name])
	}
	fmt.Fprintf(&harness, "std::cout<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s().size()<<' '<<%s().size()<<' '<<%s().size()<<'\\n';}}\n", symbols["OnceSlice"], symbols["OnceSearch"], symbols["OnceReverse"], symbols["LiteralReverse"], symbols["LiteralSlice"], symbols["LiteralEmpty"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	cases := collectionInputs()
	for _, row := range cases {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, row.start, row.end, flag)
		want.WriteString(collectionExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input rows × 12 element types per active mode; seven complete array results and seven scalar results per type, plus three ordered owner traces", len(cases))
}
