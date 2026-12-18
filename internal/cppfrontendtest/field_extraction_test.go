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

func TestCPPFrontendFieldExtraction(t *testing.T) {
	ok := t.Run("Promotions", testFieldExtractionPromotions)
	ok = t.Run("Inputs", testFieldExtractionInputs) && ok
	for _, group := range []struct {
		name string
		run  func(*testing.T)
	}{{"OwnerInputs", testOwnerArgumentInputs}, {"BoundedInputs", testBoundedSnapshotInputs}, {"FactoryInputs", testOwnerFactoryInputs}, {"NativeFactoryInputs", testNativeFactoryInputs}, {"NativeInputs", testNativeControlInputs}, {"SelectionInputs", testNativeSelectionInputs}, {"NativeArgumentInputs", testNativeArgumentInputs}, {"GenericInputs", testGenericOwnerInputs}, {"FieldInputs", testFieldArgumentInputs}, {"RefInputs", testFieldRefInputs}, {"MutableInputs", func(t *testing.T) { testMutableOwnerFieldInputs(t) }}, {"PreviousFieldInputs", testTemporaryFieldInputs}, {"ReplacementInputs", testFieldReplacementInputs}} {
		ok = t.Run(group.name, group.run) && ok
	}
	ok = t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/field-extraction.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	}) && ok
	ok = t.Run("Matrix", testFieldExtractionMatrix) && ok
	ok = t.Run("Library", testFieldExtractionLibrary) && ok
	ok = t.Run("Allocation", testFieldExtractionAllocation) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) {
			checkFrontendModuleMemoryCases(t, fieldExtractionCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, ownerArgumentCatalog(t)))
		})
	}
}
func testFieldExtractionMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, fieldExtractionFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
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
				t.Fatal("field extraction transport", err)
			}
			symbols := map[string]string{}
			for _, f := range kir.InferOwnership(m).Functions {
				symbols[f.Name] = f.Symbol
				if f.Name == "Mutate" || f.Name == "Pair" {
					if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
						t.Fatal("field mutable mode lost", f.Name)
					}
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
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;`)
			if symbols["EvaluateFieldExtraction"] == "" {
				t.Fatal("missing main workload")
			}
			fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateFieldExtraction"])
			for _, f := range collectionFixtures()[:9] {
				sym := symbols["TypedFieldExtraction"+f.name]
				if sym == "" {
					t.Fatal("missing payload family", f.name)
				}
				fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, sym)
			}
			h.WriteString(`std::size_t slots=0;for(const auto& slot:kir_box_slots)slots+=slot.occupied.load()?1:0;std::cout<<slots<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}`)
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				fmt.Fprint(&want, collectionToken(handwrittenFieldExtraction(seed, capacity)).token, " ")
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
					selected := right
					if seed%2 == 0 {
						selected = left
					}
					fmt.Fprint(&want, left+3, " ", left+5, " ", right+7, " ", selected, " ", selected+11, " ", left+13, " ", 5, " ")
				}
				fmt.Fprintln(&want, 0, 0, 1, 1)
			}
			checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: 19 observations and complete NUL/event strings, nine scalar payload families, stored/returned/consumed/replaced/repacked/selected record fields, native and bounded factories, one exact native creation/release and zero live slots/resources", len(lazyOwnerInputs()), capacity)
		})
	}
}
