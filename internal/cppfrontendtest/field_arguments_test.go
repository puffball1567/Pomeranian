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

func TestCPPFrontendFieldArguments(t *testing.T) {
	inputs := t.Run("Inputs", testFieldArgumentInputs)
	effects := t.Run("Effects", testFieldArgumentEffects)
	bounded := t.Run("Bounded", testFieldArgumentBounded)
	library := t.Run("Library", testFieldArgumentLibrary)
	allocation := t.Run("Allocation", testFieldArgumentAllocation)
	example := t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/field-arguments.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	mutable := t.Run("MutableRejections", func(t *testing.T) { testMutableOwnerFieldInputs(t) })
	previous := t.Run("VariableArguments", TestCPPFrontendOwnerArguments)
	if inputs && effects && bounded && library && allocation && example && mutable && previous {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			checkFrontendModuleMemoryCases(t, fieldArgumentCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}

func testFieldArgumentEffects(t *testing.T) {
	m := standardTextModule(t, fieldArgumentFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t)})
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
		t.Fatal("field argument transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if (f.Name == "Forward" || f.Name == "Recurse") && f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("missing mutable record inference", f.Name)
		}
		if f.Name == "TakePacket" && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("whole-record consume inference")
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateFieldArguments"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedFieldArguments"+f.name] == "" {
			t.Fatal("missing field payload family", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedFieldArguments"+f.name])
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenFieldArguments(seed)).token, " ")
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
			fmt.Fprint(&want, left+3, " ", right+5, " ", right+right+7, " ", right, " ", right, " ", 3, " ")
		}
		fmt.Fprintln(&want)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d Go inputs: field borrow/mutation, readonly repeated roots, independent mutable roots, forwarding/recursion, lazy controls, full event traces and nine payload families", len(lazyOwnerInputs()))
}
