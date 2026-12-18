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

func TestCPPFrontendReferenceSelection(t *testing.T) {
	inputs := t.Run("Inputs", testRefSelectionInputs)
	effects := t.Run("Effects", testRefSelectionEffects)
	bounded := t.Run("Bounded", testRefSelectionBounded)
	library := t.Run("Library", testRefSelectionLibrary)
	previous := t.Run("FieldReferences", testFieldRefEffects)
	rejected := t.Run("ScalarReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/reference-selection.kirsrc")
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
	if inputs && effects && bounded && library && previous && rejected && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, refSelectionCompilerCases(t)) })
	}
}

func testRefSelectionEffects(t *testing.T) {
	m := standardTextModule(t, refSelectionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable selection transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(`
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){`)
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateSelect"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedSelect"+f.name] == "" {
			t.Fatal("missing typed selector")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedSelect"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenRefSelection(seed)).token, " ")
		flag := int64(0)
		if seed%2 == 0 {
			flag = 1
		}
		for _, f := range collectionFixtures()[:9] {
			var value int64
			if f.name == "boolean" {
				if seed >= 0 {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, seed)
			}
			fmt.Fprint(&want, value, " ", flag, " ", flag, " ", 1-flag, " ", value*flag, " ", 1, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: selected field origins/aliases/null/nesting, reached-only guard counts, parameter selection, transient observations, post-scope writes/transfers, callback-local views and nine payload families", len(rows))
}
