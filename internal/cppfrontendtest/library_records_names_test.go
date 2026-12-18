package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendLibraryRecordsNameLookup(t *testing.T) {
	const source = `type Value={std:string;value:int64};
export function std(p:Value):Value{p.std+="!";return p;}
export function kir_library_to_private(p:Value):Value{p.value+=1;return p;}
export function kir_library_to_public(p:Value):Value{p.value*=2;return p;}`
	data, d, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	const client = `#include "library.hpp"
#include <iostream>
using Value=sample::types::functions::std::Parameter0;
static_assert(::std::is_same_v<Value,sample::types::functions::kir_library_to_private::Result>);
int main(){::std::int64_t x;while(::std::cin>>x){Value p{};p.std="text";p.value=x;
const auto result=sample::kir_library_to_public(sample::kir_library_to_private(sample::std(p)));
::std::cout<<p.std<<' '<<p.value<<' '<<result.std<<' '<<result.value<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintf(&want, "text %d text! %d\n", x, (x+1)*2)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results) verify fully qualified public types and adapters despite user-defined name collisions")
}
