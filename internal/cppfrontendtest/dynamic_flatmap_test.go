package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicFlatMap(t *testing.T) {
	if !t.Run("Transport", testDynamicFlatMapTransport) {
		return
	}
	ok := t.Run("Effects", testDynamicFlatMapEffects)
	ok = t.Run("Differential", testDynamicFlatMapDifferential) && ok
	ok = t.Run("CrossTypes", testDynamicFlatMapCrossTypes) && ok
	ok = t.Run("Modules", testDynamicFlatMapModules) && ok
	ok = t.Run("Library", testDynamicFlatMapLibrary) && ok
	ok = t.Run("Rejections", testDynamicFlatMapRejections) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicFlatMapCompilerMemory)
	}
}

func testDynamicFlatMapTransport(t *testing.T) {
	for _, source := range []string{dynamicFlatMapSource(), dynamicFlatMapEffectsSource} {
		m := floatingClassificationModule(t, source)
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
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicFlatMapLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "flatmap_api"); err != nil {
		t.Fatal(err)
	}
}

const dynamicFlatMapWriterCPP = `
#include <bit>
#include <cstdint>
#include <iostream>
#include <string>
#include <type_traits>
#include <vector>
template <typename T> static void WriteValue(T value){
 if constexpr(std::is_same_v<T,std::string>){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex[(c>>4)&15]<<hex[c&15];}
 else if constexpr(std::is_same_v<T,float>)std::cout<<std::bit_cast<std::uint32_t>(value);
 else if constexpr(std::is_same_v<T,double>)std::cout<<std::bit_cast<std::uint64_t>(value);
 else std::cout<<static_cast<std::uint64_t>(value);
 std::cout<<' ';
}
template <typename T> static void WriteValues(const std::vector<T>& values){std::cout<<values.size()<<' ';for(T value:values)WriteValue(value);}
int main(){std::uint64_t seed;std::uint32_t n;bool missing;while(std::cin>>seed>>n>>missing){
`

func flatMapModuleCPP(t *testing.T) ([]byte, map[string]string) {
	t.Helper()
	m := floatingClassificationModule(t, dynamicFlatMapSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	return cpp, symbols
}

func testDynamicFlatMapDifferential(t *testing.T) {
	cpp, symbols := flatMapModuleCPP(t)
	var harness strings.Builder
	harness.WriteString(dynamicFlatMapWriterCPP)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto xs=%s(seed,n);const auto needle=%s(seed,missing);", symbols["Make"+f.name], symbols["Needle"+f.name])
		for _, op := range []string{"Identity", "Fixed", "Empty"} {
			fmt.Fprintf(&harness, "WriteValues(%s(xs));", symbols[op+f.name])
		}
		fmt.Fprintf(&harness, "WriteValues(%s(xs,needle));", symbols["Words"+f.name])
		for _, output := range []string{"string", "uint64"} {
			fmt.Fprintf(&harness, "WriteValues(%s(xs,needle,seed));", symbols["Expand"+f.name+output])
		}
		harness.WriteString("WriteValues(xs);}\n")
	}
	fmt.Fprintf(&harness, "{const auto xs=%s(seed,n);WriteValues(%s(xs,!missing));WriteValues(%s(xs));}std::cout<<'\\n';}}\n", symbols["Makeint64"], symbols["Coalesced"], symbols["Nested"])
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
		want.WriteString(dynamicFlatMapExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct input tuples × 12 input types: seven complete arrays per type, plus coalesced/nested arrays; fixed 0/1/2 and variable 0/1/2 chunks", len(rows))
}

func testDynamicFlatMapCrossTypes(t *testing.T) {
	cpp, symbols := flatMapModuleCPP(t)
	var harness strings.Builder
	harness.WriteString(dynamicFlatMapWriterCPP)
	for _, input := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto xs=%s(seed,n);const auto needle=%s(seed,missing);", symbols["Make"+input.name], symbols["Needle"+input.name])
		for _, output := range collectionFixtures() {
			fmt.Fprintf(&harness, "WriteValues(%s(xs,needle,seed));", symbols["Expand"+input.name+output.name])
		}
		harness.WriteString("}\n")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := flatMapCrossInputs()
	for _, row := range rows {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, flag)
		for _, f := range collectionFixtures() {
			values, needle := f.values(row.seed)[:int(row.n)], f.find(row.seed, row.missing)
			for _, g := range collectionFixtures() {
				writeCollection(&want, flatMapExpansion(row, values, needle, g))
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("12 × 12 input/output type pairs × %d distinct tuples, comparing complete variable-length returned arrays", len(rows))
}
