package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendSharedControls(t *testing.T) {
	inputs := t.Run("Inputs", testSharedControlInputs)
	effects := t.Run("Effects", testSharedControlEffects)

	allocation := t.Run("Allocation", testSharedControlAllocation)
	library := t.Run("Library", testSharedControlLibrary)
	previous := t.Run("SharedRejections", TestCPPFrontendSharedBoxesRejections)
	loops := t.Run("LoopRejections", testLoopJoinInputs)
	switches := t.Run("SwitchRejections", testSwitchJoinInputs)
	if inputs && effects && allocation && library && previous && loops && switches {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, sharedControlCompilerCases(t)) })
	}
}
func testSharedControlEffects(t *testing.T) {
	m := standardTextModule(t, sharedControlFiles(), "main.kirsrc", sourcecompiler.Options{})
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

		if (f.Name == "Retain" || f.Name == "TextKeep" || f.Name == "LoopCopy") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("readonly handle copy must borrow", f.Name)
		}
		if f.Name == "Rebind" && f.Parameters[0].Ownership != kir.OwnershipValue {
			t.Fatal("rebound parameter must own a value copy")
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateSharedControl"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedSharedControl"+f.name] == "" {
			t.Fatal("missing payload", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedSharedControl"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenSharedControl(seed)).token, " ")

		for _, f := range collectionFixtures()[:9] {
			value := int64(0)
			if f.name == "boolean" {
				if seed >= 0 {
					value = 1
				}
			} else {
				value = ownerSelectionInteger(f.name, seed)
			}
			fmt.Fprint(&want, value, " ", 1, " ", 0, " ", 1, " ", 0, " ", 0, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d Go oracle inputs: shared/weak control lifetimes, scoped aliases, fallthrough and dynamic labels, while/for/do, jump cleanup, weak identity/expiration, retained/rebound parameters, capture-free callback-local handles, nine payload families", len(rows))
}
