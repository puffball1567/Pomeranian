package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendSwitchJoins(t *testing.T) {
	inputs := t.Run("Inputs", testSwitchJoinInputs)
	effects := t.Run("Effects", testSwitchJoinEffects)
	bounded := t.Run("Bounded", testSwitchJoinBounded)
	library := t.Run("Library", testSwitchJoinLibrary)
	previous := t.Run("TerminalRejections", testTerminalSwitchInputs)
	borrowed := t.Run("BorrowRejections", testBorrowSwitchInputs)
	if inputs && effects && bounded && library && previous && borrowed {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, switchJoinCompilerCases(t)) })
	}
}
func testSwitchJoinEffects(t *testing.T) {
	m := standardTextModule(t, switchJoinFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("join transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if (f.Name == "Rebuild" || f.Name == "Falling") && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("caller must consume incoming owner", f.Name)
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateJoins"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedJoins"+f.name] == "" {
			t.Fatal("missing payload", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedJoins"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenSwitchJoins(seed)).token, " ")
		chosen, tag := seed, int64(2)
		if seed%2 != 0 {
			chosen = ^seed
			tag = 3
		}
		for _, f := range collectionFixtures()[:9] {
			value := int64(0)
			if f.name == "boolean" {
				value = 0
				if seed%2 == 0 && seed >= 0 || seed%2 != 0 && seed < 0 {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, chosen)
			}
			fmt.Fprint(&want, value, " ", value, " ", tag, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d Go oracle inputs: consume/reinitialize joins, conditional breaks/returns, fallthrough and dynamic labels, prior moves, nested switch/loop breaks, no-match paths, iteration-local owners, scoped references, callbacks, saved metadata and nine Box/record payload families", len(rows))
}
