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

func TestCPPFrontendNativeFactories(t *testing.T) {
	inputs := t.Run("Inputs", testNativeFactoryInputs)
	matrix := t.Run("Matrix", testNativeFactoryMatrix)
	library := t.Run("Library", testNativeFactoryLibrary)
	allocation := t.Run("Allocation", testNativeFactoryAllocation)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/native-factories.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		capacity := uint32(1)
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity, CPPBindings: ownerArgumentCatalog(t)})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
	})
	snapshots := t.Run("SnapshotInputs", testBoundedSnapshotInputs)
	generics := t.Run("GenericInputs", testGenericOwnerInputs)
	fields := t.Run("FieldInputs", testFieldArgumentInputs)
	previous := t.Run("OwnerFactoryInputs", testOwnerFactoryInputs)
	native := t.Run("NativeInputs", testNativeControlInputs)
	if inputs && matrix && library && allocation && example && snapshots && generics && fields && previous && native {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			checkFrontendModuleMemoryCases(t, nativeFactoryCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}
func testNativeFactoryMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, nativeFactoryFiles(), "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity, CPPBindings: ownerArgumentCatalog(t)})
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
				t.Fatal("native factory transport", err)
			}
			symbols := map[string]string{}
			for _, f := range kir.InferOwnership(m).Functions {
				symbols[f.Name] = f.Symbol
				if (f.Name == "Drop" || f.Name == "TakeBox" || f.Name == "TakeRecord" || f.Name == "TakePool") && f.Parameters[0].Ownership != kir.OwnershipConsume {
					t.Fatal("native factory changed consume inference", f.Name)
				}
				if (f.Name == "MutPool" || f.Name == "GMutPool") && f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
					t.Fatal("native factory changed mutation inference", f.Name)
				}
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			var h, input, want strings.Builder
			h.WriteString(`
#include <iostream>
static std::size_t Live(){std::size_t n=0;for(const auto& slot:kir_box_slots)n+=slot.occupied.load()?1:0;return n;}
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){`)
			fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' '<<Live()<<' '<<native_fixture::live<<' ';`, symbols["EvaluateNativeFactories"])
			for _, f := range collectionFixtures()[:9] {
				if symbols["TypedNativeFactories"+f.name] == "" {
					t.Fatal("missing native factory family", f.name)
				}
				fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<Live()<<' '<<native_fixture::live<<' ';`, symbols["TypedNativeFactories"+f.name])
			}
			fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<Live()<<' '<<native_fixture::live;`, symbols["EvaluateNativeLazy"])
			h.WriteString(`std::cout<<'\n';}}`)
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				fmt.Fprint(&want, collectionToken(handwrittenNativeFactories(seed, capacity)).token, " 0 0 ")
				for _, f := range collectionFixtures()[:9] {
					for _, v := range handwrittenNativeFactoryTyped(f.name, seed, capacity) {
						fmt.Fprint(&want, v, " ")
					}
					fmt.Fprint(&want, "0 0 ")
				}
				for _, v := range handwrittenNativeLazy(seed) {
					fmt.Fprint(&want, v, " ")
				}
				fmt.Fprint(&want, "0 0")
				fmt.Fprintln(&want)
			}
			checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: full 26-value/event strings, nine payload families, native/field/whole/bounded owners, native lazy scalar joins, selected transfers, callee allocation after snapshot release and zero live slots/resources", len(lazyOwnerInputs()), capacity)
		})
	}
}
