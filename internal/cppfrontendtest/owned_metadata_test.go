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

func TestCPPFrontendOwnedMetadata(t *testing.T) {
	inputs := t.Run("Inputs", testOwnedMetadataInputs)
	effects := t.Run("Effects", testOwnedMetadataEffects)
	bounded := t.Run("Bounded", testOwnedMetadataBounded)
	library := t.Run("Library", testOwnedMetadataLibrary)
	previous := t.Run("BoxFields", testMutableOwnerFieldEffects)
	previousRejected := t.Run("BoxFieldRejections", func(t *testing.T) { testMutableOwnerFieldInputs(t) })
	owners := t.Run("OwnedRecords", TestCPPFrontendOwnedRecordsDifferential)
	rejected := t.Run("OwnedRecordRejections", TestCPPFrontendOwnedRecordsRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/owned-record-metadata.kirsrc")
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
	if inputs && effects && bounded && library && previous && previousRejected && owners && rejected && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, ownedMetadataCompilerCases(t)) })
	}
}

func testOwnedMetadataEffects(t *testing.T) {
	m := standardTextModule(t, ownedMetadataFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable metadata transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		switch f.Name {
		case "Update", "Forward", "Recursive":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("missing mutable record signature", f.Name)
			}
		case "TakeAfter":
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("whole transfer must dominate metadata mutation")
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
			t.Fatal("missing typed metadata evaluator")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenOwnedMetadata(seed)).token, " ")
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
			fmt.Fprint(&want, left, " ", right, " ", left, " ", seed+1, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: mutable metadata, forwarded/recursive calls, ordered selectors/RHS, snapshots, nested records, fixed/dynamic arrays, Map replacement, Box composition, later whole transfers and nine payload families", len(rows))
}
