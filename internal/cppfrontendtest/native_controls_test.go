package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeControls(t *testing.T) {
	inputs := t.Run("Inputs", testNativeControlInputs)
	effects := t.Run("Effects", testNativeControlEffects)
	library := t.Run("Library", testNativeControlLibrary)
	rejections := t.Run("NativeRejections", TestCPPFrontendNativeObjectsRejections)
	signatures := t.Run("Signatures", TestCPPFrontendNativeObjectsSignatures)
	loops := t.Run("LoopRejections", testLoopJoinInputs)
	switches := t.Run("SwitchRejections", testSwitchJoinInputs)
	if inputs && effects && library && rejections && signatures && loops && switches {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := nativeControlCatalog(t)
			cases := nativeControlCompilerCases(t)
			prelude := nativeControlPrelude(t, catalog)
			checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
		})
	}
}
func testNativeControlEffects(t *testing.T) {
	m := standardTextModule(t, nativeControlFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeControlCatalog(t)})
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
		t.Fatal("native transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if (f.Name == "Cycle" || f.Name == "ForCycle" || f.Name == "DoCycle" || f.Name == "SwitchCycle" || f.Name == "Stop") && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("native consume inference", f.Name)
		}
		if f.Name == "Probe" && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("native readonly guard")
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	h := fmt.Sprintf(`
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(%s(seed));std::cout<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}`, symbols["EvaluateNativeControl"])
	var input, want strings.Builder
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		value, created := handwrittenNativeControl(seed)
		fmt.Fprintln(&want, collectionToken(value).token, 0, created, created)
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d Go oracle inputs: native construction/mutation, loop restoration, switch fallthrough/labels, consuming returns/breaks, callback-local owners, exact resource counts and zero surviving native resources", len(rows))
}
