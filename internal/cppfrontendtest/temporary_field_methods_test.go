package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTemporaryFieldMethods(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": temporaryFieldMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("owned method transport", err)
	}
	cpp, err := kir.EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range n.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(`#include <iostream>
#include <bit>
static void Text(const std::string& s){constexpr char digits[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<digits[c>>4]<<digits[c&15];}
int main(){std::uint64_t seed;while(std::cin>>seed){`)
	for _, f := range collectionFixtures() {
		name := symbols["TemporaryField_"+f.name]
		if name == "" {
			t.Fatal("missing owned evaluator", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed)){`, name)
		switch f.name {
		case "string":
			h.WriteString(`Text(v);std::cout<<' ';`)
		case "float32":
			h.WriteString(`std::cout<<std::bit_cast<std::uint32_t>(v)<<' ';`)
		case "float64":
			h.WriteString(`std::cout<<std::bit_cast<std::uint64_t>(v)<<' ';`)
		default:
			h.WriteString(`std::cout<<static_cast<std::uint64_t>(v)<<' ';`)
		}
		h.WriteString("}")
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			for _, v := range handwrittenTemporaryFieldProfile(f, uint64(seed)) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs × twelve Box payload types × eighteen full values; temporary-field read/mutable/consume modes, retained roots, lazy selection, defaults, generic values, arrays and exact floating bits", len(lazyOwnerInputs()))
}
