package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicSort(t *testing.T) {
	if !t.Run("Transport", testDynamicSortTransport) {
		return
	}
	ok := t.Run("Effects", testDynamicSortEffects)
	ok = t.Run("Differential", testDynamicSortDifferential) && ok
	ok = t.Run("RunBoundaries", testDynamicSortRunBoundaries) && ok
	ok = t.Run("Modules", testDynamicSortModules) && ok
	ok = t.Run("Library", testDynamicSortLibrary) && ok
	ok = t.Run("Rejections", testDynamicSortRejections) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicSortCompilerMemory)
	}
}

func testDynamicSortTransport(t *testing.T) {
	// Preflight every native source fixture before the expensive native matrix.
	for _, source := range []string{dynamicSortSource(), dynamicSortEffectsSource} {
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
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicSortLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "sort_api"); err != nil {
		t.Fatal(err)
	}
}

func kirCPPForDynamicSort(m kir.Module, name string) ([]byte, error) {
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		return nil, err
	}
	for _, f := range m.Functions {
		if f.Name == name {
			return append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", f.Symbol))...), nil
		}
	}
	return nil, fmt.Errorf("missing sort fixture function %s", name)
}

func testDynamicSortDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicSortSource())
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
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto values=%s(seed,n);", symbols["Make"+f.name])
		for _, name := range []string{"Asc", "Desc", "Ties", "Right"} {
			fmt.Fprintf(&harness, "WriteValues(%s(values));", symbols[name+f.name])
		}
		for _, key := range dynamicSortKeyTypes {
			fmt.Fprintf(&harness, "WriteValues(%s(values,seed));", symbols["Key"+f.name+key])
		}
		fmt.Fprintf(&harness, "WriteValues(%s(values));WriteValues(values);}\n", symbols["ValueKey"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := dynamicSortInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n)
		want.WriteString(dynamicSortExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct seed/length pairs × 12 element types: 16 complete arrays per type, all four signed comparator widths and ten key types", len(rows))
}
