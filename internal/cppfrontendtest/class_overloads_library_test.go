package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassOverloadsLibrary(t *testing.T) {
	source := classOverloadsDeclarations + strings.Replace(classOverloadsEvaluate, "function Evaluate", "export function Evaluate", 1) +
		`export function Make(n:int64):Envelope{return new Envelope(n);}
export function Measure(value:Envelope):int64{return value.Score();}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	library, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	const client = `#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x){auto p=sample::Make(x%31);auto saved=p;p.data="changed";std::cout<<sample::Evaluate(x)<<' '<<sample::Measure(saved)<<' '<<sample::Measure(p)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": library.Source, "library.hpp": library.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		p := envelopeNumber(x % 31)
		saved := p
		p.data = "changed"
		fmt.Fprintln(&want, classOverloadsOracle(x), saved.score(), p.score())
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results) match handwritten Go through separately compiled overload-using public wrappers and owning class-origin values")
}
