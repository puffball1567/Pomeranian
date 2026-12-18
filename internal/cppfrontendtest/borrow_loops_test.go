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

func TestCPPFrontendBorrowLoops(t *testing.T) {
	inputs := t.Run("Inputs", testBorrowLoopInputs)
	effects := t.Run("Effects", testBorrowLoopEffects)
	bounded := t.Run("Bounded", testBorrowLoopBounded)
	library := t.Run("Library", testBorrowLoopLibrary)
	previous := t.Run("ReferenceSelection", testRefSelectionEffects)
	refs := t.Run("ReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	records := t.Run("RecordRejections", TestCPPFrontendOwnedRecordsRejections)
	owners := t.Run("OwnerRejections", TestCPPFrontendOwnedValuesRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/borrow-loops.kirsrc")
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
	if inputs && effects && bounded && library && previous && refs && records && owners && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, borrowLoopCompilerCases(t)) })
	}
}

func testBorrowLoopEffects(t *testing.T) {
	m := standardTextModule(t, borrowLoopFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("loop transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "RunWhile" && (f.Parameters[0].Ownership != kir.OwnershipBorrowMut || f.Parameters[1].Ownership != kir.OwnershipBorrowMut) {
			t.Fatal("loop mutation inference lost", f.Parameters)
		}
		if f.Name == "Nested" && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("loop observation must borrow", f.Parameters)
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateLoop"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedLoop"+f.name] == "" {
			t.Fatal("missing typed loop")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedLoop"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenBorrowLoop(seed)).token, " ")
		for _, f := range collectionFixtures()[:9] {
			var value int64
			if f.name == "boolean" {
				if seed >= 0 {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, seed)
			}
			fmt.Fprint(&want, value, " ", 3, " ", 1, " ", 1, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: while/for/do, ordered guards/posts, break/continue/return cleanup, local owner moves, nested loops, selected/local/outer views, callback loops and nine payload families", len(rows))
}
