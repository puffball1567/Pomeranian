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

func TestCPPFrontendBorrowSwitch(t *testing.T) {
	inputs := t.Run("Inputs", testBorrowSwitchInputs)
	effects := t.Run("Effects", testBorrowSwitchEffects)
	bounded := t.Run("Bounded", testBorrowSwitchBounded)
	library := t.Run("Library", testBorrowSwitchLibrary)
	loops := t.Run("BorrowLoops", testBorrowLoopEffects)
	scalar := t.Run("ScalarSwitch", TestCPPFrontendSwitchDifferential)
	rejected := t.Run("SwitchRejections", TestCPPFrontendSwitchRejections)
	refs := t.Run("ReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/borrow-switch.kirsrc")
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
	if inputs && effects && bounded && library && loops && scalar && rejected && refs && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, borrowSwitchCompilerCases(t)) })
	}
}
func testBorrowSwitchEffects(t *testing.T) {
	m := standardTextModule(t, borrowSwitchFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("switch transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "Mark" && (f.Parameters[0].Ownership != kir.OwnershipBorrow || f.Parameters[1].Ownership != kir.OwnershipBorrowMut) {
			t.Fatal("dispatch borrowing inference lost", f.Parameters)
		}
		if f.Name == "LoopSwitch" && f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("case mutation inference lost", f.Parameters)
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateSwitch"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedSwitch"+f.name] == "" {
			t.Fatal("missing typed switch")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedSwitch"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenBorrowSwitch(seed)).token, " ")
		visits := 1
		if seed%3 == 0 {
			visits = 2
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
			fmt.Fprint(&want, value, " ", visits, " ", 1, " ", 1, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: integer/string/bool dispatch, ordered labels and reached-only matching, default/fallthrough, case-local moves/returns, nested loop/switch cleanup, outer/null/local/selected views, callback switches and nine payload families", len(rows))
}
