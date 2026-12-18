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

func TestCPPFrontendFieldReferences(t *testing.T) {
	inputs := t.Run("Inputs", testFieldRefInputs)
	effects := t.Run("Effects", testFieldRefEffects)
	bounded := t.Run("Bounded", testFieldRefBounded)
	library := t.Run("Library", testFieldRefLibrary)
	previous := t.Run("ScalarReferences", TestCPPFrontendScalarReferencesDifferential)
	rejected := t.Run("ScalarReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	compatibility := t.Run("KoichiroVerifiedImportCLI", TestCPPFrontendVerifiedImportModulesAndCLI)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/record-field-references.kirsrc")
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
	if inputs && effects && bounded && library && previous && rejected && compatibility && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, fieldRefCompilerCases(t)) })
	}
}

func testFieldRefEffects(t *testing.T) {
	m := standardTextModule(t, fieldRefFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable field-reference transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "Observe" && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("observation must retain readonly record borrowing")
		}
		if f.Name == "MutateOther" && f.Parameters[1].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("independent mutable record lost its effect")
		}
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["Typed"+f.name] == "" {
			t.Fatal("missing typed reference evaluator")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenFieldRefs(seed)).token, " ")
		for _, f := range collectionFixtures()[:9] {
			var value int64
			if f.name == "boolean" {
				if seed >= 0 {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, seed)
			}
			fmt.Fprint(&want, value, " ", 1, " ", 1, " ", 0, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: field Ref identity/null/read/aliasing, lazy observations, independent mutation, scope-ended replacement/metadata/moves, callback-local views and nine payload families", len(rows))
}
