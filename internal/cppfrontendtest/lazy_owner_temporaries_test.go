package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendLazyOwnerTemporaries(t *testing.T) {
	inputs := t.Run("Inputs", testLazyOwnerTemporaryInputs)
	effects := t.Run("Effects", testLazyOwnerTemporaryEffects)
	bounded := t.Run("Bounded", testLazyOwnerTemporaryBounded)
	library := t.Run("Library", testLazyOwnerTemporaryLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/lazy-owner-temporaries.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	previous := t.Run("PreviousInputs", testLazyOwnerInputs)
	selection := t.Run("PreviousSelectionInputs", testOwnerSelectionInputs)
	if inputs && effects && bounded && library && example && previous && selection {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := lazyOwnerTemporaryCompilerCases(t)
			raw := make([]standardTextCompilerInput, len(cases))
			for i, c := range cases {
				raw[i] = standardTextCompilerInput{c.path, c.frontendReject}
			}
			checkFrontendModuleMemoryCases(t, raw)
		})
	}
}

func testLazyOwnerTemporaryEffects(t *testing.T) {
	m := standardTextModule(t, lazyOwnerTemporaryFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable temporary-owner transport", err)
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
		t.Fatal("missing temporary-owner evaluation")
	}
	fmt.Fprintf(&h, `WriteText(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["Typed"+f.name] == "" {
			t.Fatal("missing typed observation", f.name)
		}
		fmt.Fprintf(&h, `std::cout<<%s(seed)<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenLazyOwnerTemporaries(seed)).token, " ")
		n := seed % 1000
		for _, f := range collectionFixtures()[:9] {
			v := n
			if n%2 != 0 {
				v = n + 1
			}
			if f.name == "boolean" {
				b := n >= 0
				if n%2 != 0 {
					b = n < 0
				}
				v = 0
				if b {
					v = 1
				}
			} else {
				v = ownerSelectionInteger(f.name, v)
			}
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: complete branch values, nine scalar owner families, ordered factory traces, borrowed/consumed records and temporary cleanup", len(rows))
}
