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

func TestCPPFrontendNativeArguments(t *testing.T) {
	inputs := t.Run("Inputs", testNativeArgumentInputs)
	matrix := t.Run("Matrix", testNativeArgumentMatrix)
	library := t.Run("Library", testNativeArgumentLibrary)
	allocation := t.Run("Allocation", testNativeArgumentAllocation)
	example := t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/native-arguments.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t)})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
	})
	factories := t.Run("FactoryInputs", testNativeFactoryInputs)
	controls := t.Run("NativeInputs", testNativeControlInputs)
	owners := t.Run("OwnerFactoryInputs", testOwnerFactoryInputs)
	fields := t.Run("FieldInputs", testFieldArgumentInputs)
	selections := t.Run("SelectionInputs", testNativeSelectionInputs)
	if inputs && matrix && library && allocation && example && factories && controls && owners && fields && selections {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			checkFrontendModuleMemoryCases(t, nativeArgumentCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}
func testNativeArgumentMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, nativeArgumentFiles(), "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity, CPPBindings: ownerArgumentCatalog(t)})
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
				t.Fatal("native selection transport", err)
			}
			symbols := map[string]string{}
			for _, f := range kir.InferOwnership(m).Functions {
				symbols[f.Name] = f.Symbol
				if f.Name == "TakeArg" {
					for _, p := range f.Parameters[:1] {
						if p.Ownership != kir.OwnershipConsume {
							t.Fatal("native selection lost inferred consume", f.Name, p)
						}
					}
				}
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			h := fmt.Sprintf(`
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(%s(seed));std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<' '<<live<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}`, symbols["EvaluateNativeArguments"])
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				created := 25
				fmt.Fprintln(&input, seed)
				fmt.Fprintln(&want, collectionToken(handwrittenNativeArguments(seed, capacity)).token, 0, 0, created, created)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: 21 full observations, embedded NUL/event strings, 25 exact resource creations/releases, constructor/selected/nested native arguments, borrowed/mutable/consumed calls and zero surviving slots/resources", len(lazyOwnerInputs()), capacity)
		})
	}
}
