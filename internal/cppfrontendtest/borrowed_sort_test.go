package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedSort(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": borrowedSortSource()}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(`#include <iostream>
#include <bit>
template<class T>static void Write(T v){if constexpr(std::is_same_v<T,std::string>){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:v)std::cout<<hex[c>>4]<<hex[c&15];}else if constexpr(std::is_same_v<T,float>)std::cout<<std::bit_cast<std::uint32_t>(v);else if constexpr(std::is_same_v<T,double>)std::cout<<std::bit_cast<std::uint64_t>(v);else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t seed;while(std::cin>>seed){`)
	for _, f := range collectionFixtures() {
		fn, ok := functions["Sorted_"+f.name]
		if !ok {
			t.Fatal("missing borrowed sort evaluator", f.name)
		}
		fmt.Fprintf(&h, "{const auto result=%s(seed);", fn.Symbol)
		for _, field := range []string{"values", "ids", "stats"} {
			index, _, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal("missing sort observation field", field)
			}
			fmt.Fprintf(&h, "for(auto value:result.F%d)Write(value);", index)
		}
		h.WriteString("}")
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			values := borrowedSortReference(f, uint64(seed))
			if len(values) != 58 {
				t.Fatal("sort reference shape", len(values))
			}
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d observations × 12 payload types × 58 complete values = %d values/mode; permutations, stable keys, unchanged sources, callback counts and complete receiver traces", len(lazyOwnerInputs()), len(lazyOwnerInputs())*12*58)
}
