package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendClassSetters(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": classSetterSource()}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("setter transport", err)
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
	h.WriteString(`
#include <iostream>
#include <bit>
static void Text(const std::string& s){constexpr char digits[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<digits[c>>4]<<digits[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){`)
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures() {
		if symbols["Typed_"+f.name] == "" {
			t.Fatal("missing typed setter", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(static_cast<std::uint64_t>(seed))){`, symbols["Typed_"+f.name])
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
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenClassSetters(seed)).token, " ")
		for _, f := range collectionFixtures() {
			v := f.values(uint64(seed))
			for _, i := range []int{0, 1, 0, 0, 0} {
				fmt.Fprint(&want, v[i].token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d Go inputs: full owning-state strings and twelve five-value typed getter/setter/snapshot matrices; early return, quoted assignment, parameter replacement, bound methods and failed-update preservation", len(lazyOwnerInputs()))
}
