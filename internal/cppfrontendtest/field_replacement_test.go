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

func TestCPPFrontendFieldReplacement(t *testing.T) {
	inputs := t.Run("Inputs", testFieldReplacementInputs)
	effects := t.Run("Effects", testFieldReplacementEffects)
	bounded := t.Run("Bounded", testFieldReplacementBounded)
	library := t.Run("Library", testFieldReplacementLibrary)
	metadata := t.Run("Metadata", testOwnedMetadataEffects)
	metadataInputs := t.Run("MetadataRejections", testOwnedMetadataInputs)
	fieldInputs := t.Run("MutableFieldRejections", func(t *testing.T) { testMutableOwnerFieldInputs(t) })
	owners := t.Run("OwnedRecordRejections", TestCPPFrontendOwnedRecordsRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/owner-field-replacement.kirsrc")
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
	if inputs && effects && bounded && library && metadata && metadataInputs && fieldInputs && owners && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, fieldReplacementCompilerCases(t)) })
	}
}

func testFieldReplacementEffects(t *testing.T) {
	m := standardTextModule(t, fieldReplacementFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable field replacement transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		switch f.Name {
		case "Install", "Forward":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut || f.Parameters[1].Ownership != kir.OwnershipConsume {
				t.Fatal("incorrect record/incoming Box modes", f.Name)
			}
		case "Choose":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut || f.Parameters[1].Ownership != kir.OwnershipConsume || f.Parameters[2].Ownership != kir.OwnershipConsume {
				t.Fatal("conditional incoming owners must consume")
			}
		case "Recursive":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("recursive replacement must borrow record")
			}
		case "Rebuild":
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("whole transfer must dominate replacement")
			}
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
			t.Fatal("missing typed replacement evaluator")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenFieldReplacement(seed)).token, " ")
		for _, f := range collectionFixtures()[:9] {
			var left, right int64
			if f.name == "boolean" {
				if seed >= 0 {
					left = 1
				} else {
					right = 1
				}
			} else {
				left, right = ownerSelectionInteger(f.name, seed), ownerSelectionInteger(f.name, seed+1)
			}
			selected := left
			if seed%2 == 0 {
				selected = right
			}
			fmt.Fprint(&want, right, " ", left, " ", selected, " ", seed+1, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: fresh/transferred/factory/conditional incoming owners, recursive and consuming helpers, full metadata snapshots, lazy traces, callback-local records and nine payload families", len(rows))
}
