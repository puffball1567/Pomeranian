package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

func TestCPPFrontendSetterUpdates(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": setterUpdateSource()}, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("setter update transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range decoded.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(`#include <iostream>
#include <bit>
#include <cmath>
static void Text(const std::string& s){constexpr char digits[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<digits[c>>4]<<digits[c&15];}
int main(){std::uint64_t seed;while(std::cin>>seed){`)
	for _, f := range collectionFixtures() {
		if f.name == "boolean" {
			continue
		}
		symbol := symbols["Update_"+f.name]
		if symbol == "" {
			t.Fatal("missing update evaluator", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed)){`, symbol)
		switch f.name {
		case "string":
			h.WriteString(`Text(v);std::cout<<' ';`)
		case "float32":
			h.WriteString(`if(std::isnan(v))std::cout<<"nan ";else std::cout<<std::bit_cast<std::uint32_t>(v)<<' ';`)
		case "float64":
			h.WriteString(`if(std::isnan(v))std::cout<<"nan ";else std::cout<<std::bit_cast<std::uint64_t>(v)<<' ';`)
		default:
			h.WriteString(`std::cout<<static_cast<std::uint64_t>(v)<<' ';`)
		}
		h.WriteString("}")
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, n := range setterUpdateInputs() {
		fmt.Fprintln(&input, n)
		groups := [][]collectionValue{handwrittenSetterInteger[int8](n), handwrittenSetterInteger[int16](n), handwrittenSetterInteger[int32](n), handwrittenSetterInteger[int64](n), handwrittenSetterInteger[uint8](n), handwrittenSetterInteger[uint16](n), handwrittenSetterInteger[uint32](n), handwrittenSetterInteger[uint64](n), handwrittenSetterFloat(math.Float32frombits(uint32(n))), handwrittenSetterFloat(math.Float64frombits(n)), handwrittenSetterString(n)}
		for _, g := range groups {
			for _, v := range g {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d Go inputs × eleven profiles, 171 values per row; arithmetic/bit/shift updates, prefix/postfix statement increments, setter counts, old class/bound-method snapshots and full owning strings", len(setterUpdateInputs()))
}
