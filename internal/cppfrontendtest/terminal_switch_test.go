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

func TestCPPFrontendTerminalSwitch(t *testing.T) {
	inputs := t.Run("Inputs", testTerminalSwitchInputs)
	effects := t.Run("Effects", testTerminalSwitchEffects)
	bounded := t.Run("Bounded", testTerminalSwitchBounded)
	library := t.Run("Library", testTerminalSwitchLibrary)
	previous := t.Run("BorrowSwitch", testBorrowSwitchEffects)
	rejects := t.Run("BorrowSwitchRejections", testBorrowSwitchInputs)
	refs := t.Run("ReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/terminal-switch.kirsrc")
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
	if inputs && effects && bounded && library && previous && rejects && refs && example {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, terminalSwitchCompilerCases(t)) })
	}
}
func testTerminalSwitchEffects(t *testing.T) {
	m := standardTextModule(t, terminalSwitchFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("terminal transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "PickInt" || f.Name == "ForwardPick" || f.Name == "PickBool" || f.Name == "PickText" {
			if f.Parameters[0].Ownership != kir.OwnershipConsume || f.Parameters[1].Ownership != kir.OwnershipConsume {
				t.Fatal("selection consume inference lost", f.Name, f.Parameters)
			}
		}
		if f.Name == "ConsumeOrRead" || f.Name == "Conditional" || f.Name == "Recurse" || f.Name == "NoDefault" {
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("returning case consume inference lost", f.Name)
			}
		}
		if f.Name == "Dispose" && (f.Parameters[0].Ownership != kir.OwnershipConsume || f.Parameters[1].Ownership != kir.OwnershipBorrowMut) {
			t.Fatal("bare return inference lost", f.Parameters)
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateTerminal"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedTerminal"+f.name] == "" {
			t.Fatal("missing typed terminal dispatch")
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedTerminal"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenTerminalSwitch(seed)).token, " ")
		chosen := seed
		tag := 1
		if seed%2 != 0 {
			chosen = ^seed
			tag = 2
		}
		for _, f := range collectionFixtures()[:9] {
			var value int64
			if f.name == "boolean" {
				yes := seed >= 0
				if seed%2 != 0 {
					yes = seed < 0
				}
				if yes {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, chosen)
			}
			fmt.Fprint(&want, value, " ", value, " ", tag, " ", 1, " ", 1, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: terminal integer/string/bool owner returns, mixed/no-default continuation, nested choices, recursion/forwarding, iteration-local returns, bare-return consumers, callback transfers, saved metadata and nine Box/record payload families", len(rows))
}
