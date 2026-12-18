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

func TestCPPFrontendOwnedRecordSpread(t *testing.T) {
	effects := t.Run("Effects", testOwnedSpreadEffects)
	bounded := t.Run("Bounded", testOwnedSpreadBounded)
	rejected := t.Run("Rejections", testOwnedSpreadRejections)
	previous := t.Run("Copyable", TestCPPFrontendRecordSpreadDifferential)
	owners := t.Run("OwnedRecords", TestCPPFrontendOwnedRecordsDifferential)
	oldRejected := t.Run("OwnedRecordRejections", TestCPPFrontendOwnedRecordsRejections)
	example := t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/owned-record-spread.kirsrc")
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
	if effects && bounded && rejected && previous && owners && oldRejected && example {
		t.Run("CompilerMemory", func(t *testing.T) {
			root := writeSourceModules(t, ownedSpreadFiles())
			cases := []standardTextCompilerInput{{root + "/main.kirsrc", false}}
			for _, body := range ownedSpreadRejections {
				path := writeSourceModules(t, map[string]string{"main.kirsrc": `function result():int64{` + body + `return 0;}`})
				// Ownership checking is performed after frontend lowering.
				cases = append(cases, standardTextCompilerInput{path + "/main.kirsrc", false})
			}
			checkFrontendModuleMemoryCases(t, cases)
		})
	}
}

func testOwnedSpreadEffects(t *testing.T) {
	m := standardTextModule(t, ownedSpreadFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable owned spread transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "Patch" && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("spread parameter must consume")
		}
		if f.Name == "Choose" && (f.Parameters[1].Ownership != kir.OwnershipConsume || f.Parameters[2].Ownership != kir.OwnershipConsume) {
			t.Fatal("branch owner arguments must consume")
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
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["Typed"+f.name] == "" {
			t.Fatal("missing typed evaluator", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenOwnedSpread(seed)).token, " ")
		for _, f := range collectionFixtures()[:9] {
			var left, right int64
			if f.name != "boolean" {
				left, right = ownerSelectionInteger(f.name, seed), ownerSelectionInteger(f.name, seed+1)
			}
			if f.name == "boolean" {
				left, right = 0, 0
				if seed >= 0 {
					left = 1
				} else {
					right = 1
				}
			}
			fmt.Fprint(&want, right, " ", left, " ", 42, " ", seed+1, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: whole-owner last-wins spread, ordered metadata read, replacement/drop, nine Box payloads, lazy branches, full NUL text and independent Map/array snapshots", len(rows))
}
