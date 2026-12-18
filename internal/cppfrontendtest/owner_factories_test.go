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

func TestCPPFrontendOwnerFactories(t *testing.T) {
	inputs := t.Run("Inputs", testOwnerFactoryInputs)
	matrix := t.Run("Matrix", testOwnerFactoryMatrix)
	library := t.Run("Library", testOwnerFactoryLibrary)
	allocation := t.Run("Allocation", testOwnerFactoryAllocation)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/owner-factories.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		capacity := uint32(1)
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	snapshots := t.Run("SnapshotInputs", testBoundedSnapshotInputs)
	generics := t.Run("GenericInputs", testGenericOwnerInputs)
	fields := t.Run("FieldInputs", testFieldArgumentInputs)
	if inputs && matrix && library && allocation && example && snapshots && generics && fields {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			checkFrontendModuleMemoryCases(t, ownerFactoryCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}
func testOwnerFactoryMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, ownerFactoryFiles(), "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity, CPPBindings: ownerArgumentCatalog(t)})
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
				t.Fatal("snapshot transport", err)
			}
			symbols := map[string]string{}
			for _, f := range kir.InferOwnership(m).Functions {
				symbols[f.Name] = f.Symbol
				if (f.Name == "Drop" || f.Name == "TakeBox" || f.Name == "TakeRecord" || f.Name == "Pass" || f.Name == "Replace") && f.Parameters[0].Ownership != kir.OwnershipConsume {
					t.Fatal("snapshot changed consume inference", f.Name)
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
			fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' '<<Live()<<' '<<native_fixture::live<<' ';`, symbols["EvaluateOwnerFactories"])
			for _, f := range collectionFixtures()[:9] {
				if symbols["TypedOwnerFactories"+f.name] == "" {
					t.Fatal("missing snapshot family", f.name)
				}
				fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<Live()<<' ';`, symbols["TypedOwnerFactories"+f.name])
			}
			h.WriteString(`std::cout<<'\n';}}`)
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				fmt.Fprint(&want, collectionToken(handwrittenOwnerFactories(seed, capacity)).token, " 0 0 ")
				for _, f := range collectionFixtures()[:9] {
					for _, v := range handwrittenOwnerFactoryTyped(f.name, seed, capacity) {
						fmt.Fprint(&want, v, " ")
					}
					fmt.Fprint(&want, "0 ")
				}
				fmt.Fprintln(&want)
			}
			checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: full 28-value/event strings, nine payload families, native/field/whole/bounded owners, selected transfers, callee allocation after snapshot release and zero live slots/resources", len(lazyOwnerInputs()), capacity)
		})
	}
}
