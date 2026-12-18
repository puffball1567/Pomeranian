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

func TestCPPFrontendFloatingOwners(t *testing.T) {
	ok := t.Run("Promotions", testFloatingOwnerPromotions)
	ok = t.Run("Inputs", testFloatingOwnerInputs) && ok
	for _, group := range []struct {
		name string
		run  func(*testing.T)
	}{{"OwnedRejections", TestCPPFrontendOwnedValuesRejections}, {"RefRejections", TestCPPFrontendScalarReferencesRejections}, {"SharedRejections", TestCPPFrontendSharedBoxesRejections}, {"BoundedRejections", TestCPPFrontendBoundedBoxesRejections}, {"SharedControls", testSharedControlInputs}, {"FieldRefs", testFieldRefInputs}, {"FieldExtraction", testFieldExtractionInputs}} {
		ok = t.Run(group.name, group.run) && ok
	}
	ok = t.Run("Example", func(t *testing.T) {
		b, err := os.ReadFile("../../examples/floating-owners.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(b)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	}) && ok
	ok = t.Run("Matrix", testFloatingOwnerMatrix) && ok
	ok = t.Run("Library", testFloatingOwnerLibrary) && ok
	ok = t.Run("Allocation", testFloatingOwnerAllocation) && ok
	ok = t.Run("FloatingProfile", testFloatingOwnerProfile) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, floatingOwnerCompilerCases(t)) })
	}
}
func testFloatingOwnerMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, floatingOwnerFiles(), "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("floating managed transport", err)
			}
			symbols := map[string]string{}
			for _, f := range kir.InferOwnership(m).Functions {
				for _, name := range []string{"Run64", "Run32", "Mixed", "Pass64", "Pass32"} {
					if f.Name != name && !strings.HasSuffix(f.Name, "_"+name) {
						continue
					}
					if symbols[name] != "" {
						t.Fatal("ambiguous test function", name)
					}
					symbols[name] = f.Symbol
					if (name == "Pass64" || name == "Pass32") && f.Parameters[0].Ownership != kir.OwnershipConsume {
						t.Fatal("float owner consume inference", f.Name)
					}
				}
			}
			if len(symbols) != 5 {
				t.Fatal("missing matrix functions", symbols)
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t x,y;bool flag;while(std::cin>>a>>b>>x>>y>>flag){for(auto v:%s(a,b,flag))std::cout<<v<<' ';for(auto v:%s(x,y,flag))std::cout<<v<<' ';for(auto v:%s(a,x))std::cout<<v<<' ';std::size_t occupied=0;for(const auto& slot:kir_box_slots)occupied+=slot.occupied.load()?1:0;std::cout<<occupied<<'\n';}}`, symbols["Run64"], symbols["Run32"], symbols["Mixed"])
			input, want := floatingOwnerVectors(capacity, false)
			checkMapNativeModes(t, append(cpp, []byte(h)...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d raw bit-pattern pairs at capacity %d: 36 observations per float width, mixed-width slot retention, exact NaN/signed-zero payloads, owner/ref/shared/weak/pool lifetime and zero occupied slots", len(floatingOwnerInputs()), capacity)
		})
	}
}
func floatingOwnerVectors(capacity uint32, library bool) (string, string) {
	var input, want strings.Builder
	for _, c := range floatingOwnerInputs() {
		flag := 0
		if c.flag {
			flag = 1
		}
		fmt.Fprintln(&input, c.a64, c.b64, c.a32, c.b32, flag)
		a, b, m := handwrittenFloatingOwners(c, capacity)
		for _, row := range [][]uint64{a, b, m} {
			for _, v := range row {
				fmt.Fprint(&want, v, " ")
			}
		}
		if library {
			fmt.Fprintln(&want, c.a64, uint64(c.a32))
		} else {
			fmt.Fprintln(&want, 0)
		}
	}
	return input.String(), want.String()
}
