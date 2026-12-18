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

func TestCPPFrontendGenericOwners(t *testing.T) {
	inputs := t.Run("Inputs", testGenericOwnerInputs)
	values := t.Run("Values", testGenericOwnerValues)
	bounded := t.Run("Bounded", testGenericOwnerBounded)
	library := t.Run("Library", testGenericOwnerLibrary)
	allocation := t.Run("Allocation", testGenericOwnerAllocation)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/generic-owners.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	fields := t.Run("FieldInputs", testFieldArgumentInputs)
	owners := t.Run("OwnerInputs", testOwnerArgumentInputs)
	snapshots := t.Run("SnapshotInputs", testBoundedSnapshotInputs)
	if inputs && values && bounded && library && allocation && example && fields && owners && snapshots {
		t.Run("CompilerMemory", func(t *testing.T) {
			catalog := ownerArgumentCatalog(t)
			checkFrontendModuleMemoryCases(t, genericOwnerCompilerCases(t), "--cpp-prelude", nativeControlPrelude(t, catalog))
		})
	}
}

func testGenericOwnerValues(t *testing.T) {
	m := standardTextModule(t, genericOwnerFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t)})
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
		t.Fatal("generic owner transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		switch f.Name {
		case "Keep", "Drop", "TakeRecord", "NativeDrop", "NativeKeep":
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("generic consume inference", f.Name)
			}
		case "Update", "TouchPacket", "NativeUpdate":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("generic mutation inference", f.Name)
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
int main(){std::int64_t seed;while(std::cin>>seed){`)
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["EvaluateGenericOwners"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["TypedGenericOwners"+f.name] == "" {
			t.Fatal("missing generic owner family", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["TypedGenericOwners"+f.name])
	}
	h.WriteString(`std::cout<<native_fixture::live<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenGenericOwners(seed)).token, " ")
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
			fmt.Fprint(&want, right, " ", left, " ", right, " ", left, " ", 3, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d Go inputs: 38 full values, embedded NUL strings and complete event traces; nine scalar owner families; generic copy isolation, explicit/inferred/default arguments, function/float/complex values, owner returns and identical native move counts", len(lazyOwnerInputs()))
}
