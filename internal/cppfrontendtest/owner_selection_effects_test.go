package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testOwnerSelectionEffects(t *testing.T) {
	m := standardTextModule(t, ownerSelectionFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable owner selection", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(`
#include <iostream>
static void WriteText(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){`)
	if symbols["Evaluate"] == "" {
		t.Fatal("missing effect function")
	}
	fmt.Fprintf(&h, `WriteText(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures()[:9] {
		symbol := symbols["Typed"+f.name]
		if symbol == "" {
			t.Fatal(f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbol)
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenOwnerSelection(seed)).token, " ")
		n := seed % 1000
		flag := n%2 == 0
		for _, f := range collectionFixtures()[:9] {
			a, b := n, n
			if !flag {
				a = n + 1
			}
			if n < 0 {
				b = -n
			}
			if f.name == "boolean" {
				chosen := n >= 0
				if !flag {
					chosen = n < 0
				}
				fresh := n < 0
				x, y := 0, 0
				if chosen {
					x = 1
				}
				if fresh {
					y = 1
				}
				fmt.Fprint(&want, x, " ", y, " ")
			} else {
				fmt.Fprint(&want, ownerSelectionInteger(f.name, a), " ", ownerSelectionInteger(f.name, b), " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: selected owners/constructors/factories/records, complete embedded-NUL values and traces; nine Box payload families", len(rows))
}
