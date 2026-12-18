package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnerArguments(t *testing.T) {
	inputs := t.Run("Inputs", testOwnerArgumentInputs)
	effects := t.Run("Effects", testOwnerArgumentEffects)
	bounded := t.Run("Bounded", testOwnerArgumentBounded)
	library := t.Run("Library", testOwnerArgumentLibrary)
	native := t.Run("NativeRejections", testNativeControlInputs)
	loops := t.Run("LoopRejections", testLoopJoinInputs)
	if inputs && effects && bounded && library && native && loops {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			cases := ownerArgumentCompilerCases(t)
			checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}
func testOwnerArgumentEffects(t *testing.T) {
	m := standardTextModule(t, ownerArgumentFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t)})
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
		t.Fatal("argument transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if (f.Name == "Drain" || f.Name == "DrainRecord" || f.Name == "Keep" || f.Name == "NativePass" || f.Name == "NativeDrain") && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("consume inference", f.Name)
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateOwnerArguments"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedOwnerArguments"+f.name] == "" {
			t.Fatal("missing payload family", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedOwnerArguments"+f.name])
	}
	h.WriteString(`std::cout<<native_fixture::live<<'\n';}}`)
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenOwnerArguments(seed)).token, " ")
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
			tag := seed % 1000
			fmt.Fprint(&want, left+3, " ", right+tag+5, " ", left+7, " ", right+tag+11, " ", 4, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d Go oracle inputs: readonly/mutable/consuming arguments, scalar snapshot ordering, complete event trace, Box/record nine payload families, native zero extra moves and zero live resources", len(rows))
}
