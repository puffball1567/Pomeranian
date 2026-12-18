package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericOwnerMethods(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": genericOwnerMethodsSource()}, "main.kirsrc", sourcecompiler.Options{})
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
		name := symbols["GenericMethod_"+f.name]
		if name == "" {
			t.Fatal("missing owned evaluator", f.name)
		}
		fmt.Fprintf(&h, `const auto result_%s=%s(seed);for(auto v:result_%s.F1){`, f.name, name, f.name)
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
		fmt.Fprintf(&h, "}for(auto v:result_%s.F0)std::cout<<v<<' ';", f.name)
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			values, states := handwrittenGenericMethodProfile(f, uint64(seed))
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
			for _, v := range states {
				fmt.Fprint(&want, v, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs × twelve generic value types × ten complete values and seven owner states; explicit/inferred closed templates, read/mutable/consume owner arguments, defaults, temporary receivers and exact floating bits", len(lazyOwnerInputs()))
}
