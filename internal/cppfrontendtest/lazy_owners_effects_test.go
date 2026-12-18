package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testLazyOwnerEffects(t *testing.T) {
	m := standardTextModule(t, lazyOwnerFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable lazy-owner transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluation function")
	}
	h := fmt.Sprintf(`
#include <iostream>
static void WriteText(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){WriteText(%s(seed));std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	rows := lazyOwnerInputs()
	for _, n := range rows {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, collectionToken(handwrittenLazyOwners(n)).token)
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: complete values and lazy mutation traces, conditional transfers, callback-local owners, generic imports, aggregates and floating neighbors", len(rows))
}
