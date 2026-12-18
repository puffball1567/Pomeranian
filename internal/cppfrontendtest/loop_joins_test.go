package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendLoopJoins(t *testing.T) {
	inputs := t.Run("Inputs", testLoopJoinInputs)
	effects := t.Run("Effects", testLoopJoinEffects)
	bounded := t.Run("Bounded", testLoopJoinBounded)
	library := t.Run("Library", testLoopJoinLibrary)
	previous := t.Run("TerminalRejections", testTerminalSwitchInputs)
	loops := t.Run("BorrowLoopRejections", testBorrowLoopInputs)
	refs := t.Run("ReferenceRejections", TestCPPFrontendScalarReferencesRejections)
	borrowed := t.Run("BorrowRejections", testBorrowSwitchInputs)
	if inputs && effects && bounded && library && previous && borrowed && loops && refs {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, loopJoinCompilerCases(t)) })
	}
}
func testLoopJoinEffects(t *testing.T) {
	m := standardTextModule(t, loopJoinFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		if (f.Name == "Cycle" || f.Name == "ForCycle" || f.Name == "DoCycle" || f.Name == "Stop") && f.Parameters[0].Ownership != kir.OwnershipConsume {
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateLoopJoins"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedLoopJoins"+f.name] == "" {
			t.Fatal("missing payload", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedLoopJoins"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenLoopJoins(seed)).token, " ")

		count := seed % 4
		if count < 0 {
			count = -count
		}
		for _, f := range collectionFixtures()[:9] {
			var left, right int64
			if f.name == "boolean" {
				if seed >= 0 {
					left = 1
				}
				if seed < 0 {
					right = 1
				}
			} else {
				left = ownerSelectionInteger(f.name, seed)
				right = ownerSelectionInteger(f.name, ^seed)
			}
			fmt.Fprint(&want, left, " ", right, " ", count, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d Go oracle inputs: loop consume/reinitialize backedges, continue/post ordering, while/for/do, nested loop/switch targets, zero iterations, consuming returns/breaks, scoped references, callbacks, saved metadata and nine Box/record payload families", len(rows))
}
