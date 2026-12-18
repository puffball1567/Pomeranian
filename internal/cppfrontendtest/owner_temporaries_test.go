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

func TestCPPFrontendOwnerTemporaries(t *testing.T) {
	ok := t.Run("Promotions", testOwnerTemporaryPromotions)
	ok = t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/owner-temporaries.kirsrc")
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
	for _, group := range []struct {
		name string
		run  func(*testing.T)
	}{{"OwnerInputs", testOwnerArgumentInputs}, {"BoundedInputs", testBoundedSnapshotInputs}, {"FactoryInputs", testOwnerFactoryInputs}, {"NativeFactoryInputs", testNativeFactoryInputs}, {"NativeInputs", testNativeControlInputs}, {"SelectionInputs", testNativeSelectionInputs}, {"NativeArgumentInputs", testNativeArgumentInputs}, {"GenericInputs", testGenericOwnerInputs}, {"FieldInputs", testFieldArgumentInputs}} {
		ok = t.Run(group.name, group.run) && ok
	}
	ok = t.Run("Matrix", testOwnerTemporaryMatrix) && ok
	ok = t.Run("Library", testOwnerTemporaryLibrary) && ok
	ok = t.Run("Allocation", testOwnerTemporaryAllocation) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) {
			dir := writeSourceModules(t, ownerTemporaryFiles())
			cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
			for _, source := range ownerTemporaryPromotions() {
				dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
				cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", false})
			}
			for _, c := range nativeArgumentRejections {
				dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(nativeArgumentHelpers, "export function", "function") + c.source})
				cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
			}
			checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, ownerArgumentCatalog(t)))
		})
	}
}
func testOwnerTemporaryMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, ownerTemporaryFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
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
				t.Fatal("owner temporary transport", err)
			}
			symbol := ""
			for _, f := range kir.InferOwnership(m).Functions {
				if f.Name == "EvaluateOwnerTemporaries" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing evaluation function")
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			h := fmt.Sprintf(`
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(%s(seed));std::size_t slots=0;for(const auto& slot:kir_box_slots)slots+=slot.occupied.load()?1:0;std::cout<<' '<<slots<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}`, symbol)
			input, want := ownerTemporaryVectors(capacity, false)
			checkMapNativeModes(t, append(cpp, []byte(h)...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: 21 observations, complete embedded-NUL/event strings, Box/record/pool direct, selected and nested arguments; zero remaining slots/native resources and one exact native creation/release", len(lazyOwnerInputs()), capacity)
		})
	}
}
func ownerTemporaryVectors(capacity uint32, library bool) (string, string) {
	var input, want strings.Builder
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, seed)
		if library {
			fmt.Fprintln(&want, collectionToken(handwrittenOwnerTemporaries(seed, capacity)).token, seed%1000+3, 0, 1, 1)
		} else {
			fmt.Fprintln(&want, collectionToken(handwrittenOwnerTemporaries(seed, capacity)).token, 0, 0, 1, 1)
		}
	}
	return input.String(), want.String()
}
