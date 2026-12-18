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

func TestCPPFrontendOwnerProjections(t *testing.T) {
	inputs := t.Run("Inputs", testOwnerProjectionInputs)
	effects := t.Run("Effects", testOwnerProjectionEffects)
	bounded := t.Run("Bounded", testOwnerProjectionBounded)
	library := t.Run("Library", testOwnerProjectionLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/owner-projections.kirsrc")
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
	previous := t.Run("OwnedRecords", TestCPPFrontendOwnedRecordsDifferential)
	rejections := t.Run("OwnedRecordRejections", TestCPPFrontendOwnedRecordsRejections)
	if inputs && effects && bounded && library && example && previous && rejections {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := ownerProjectionCompilerCases(t)
			raw := make([]standardTextCompilerInput, len(cases))
			for i, c := range cases {
				raw[i] = standardTextCompilerInput{c.path, c.frontendReject}
			}
			checkFrontendModuleMemoryCases(t, raw)
		})
	}
}

func testOwnerProjectionEffects(t *testing.T) {
	m := standardTextModule(t, ownerProjectionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable owner projection transport", err)
	}
	symbols := map[string]string{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if (f.Name == "ByField" || strings.HasPrefix(f.Name, "Read") || strings.HasPrefix(f.Name, "Clone")) && len(f.Parameters) > 0 && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("read-only projection signature lost its borrow", f.Name, f.Parameters[0].Ownership)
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
	if symbols["Evaluate"] == "" {
		t.Fatal("missing projection evaluator")
	}
	fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' ';`, symbols["Evaluate"])
	for _, f := range collectionFixtures()[:9] {
		if symbols["Typed"+f.name] == "" {
			t.Fatal("missing projection payload", f.name)
		}
		fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';`, symbols["Typed"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprint(&want, collectionToken(handwrittenOwnerProjections(seed)).token, " ")
		flag := seed%2 == 0
		for _, f := range collectionFixtures()[:9] {
			var left, right int64
			if f.name == "boolean" {
				if seed >= 0 {
					left = 1
				} else {
					right = 1
				}
			} else {
				left, right = ownerSelectionInteger(f.name, seed), ownerSelectionInteger(f.name, seed+1)
			}
			cloned, tag := right, seed+1
			if flag {
				cloned, tag = left, seed
			}
			fmt.Fprint(&want, left, " ", cloned, " ", tag, " ", left, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs: complete NUL/string/Map/fixed/dynamic metadata snapshots, 18 numeric fields/traces and nine payload families × four full values; borrowed field calls, temporary/selected record cleanup and callback-local factories", len(rows))
}
