package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorCompletionLibrary(t *testing.T) {
	source := constructorCompletionSource + `
export function Make(text:string,x:int64):Completed{return new Completed(x%31,text);}
export function Original(p:Completed):Completed{return p;}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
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
static void Print(const sample::types::functions::Make::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.label)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.base<<' '<<p.x<<' '<<p.rows[0]<<' '<<p.rows[1]<<' '<<static_cast<unsigned>(p.byte)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=sample::Original(p);p.label="changed";p.x=999;p.rows[0]=999;Print(saved);Print(sample::Make(s+"!",x));Print(sample::Original(saved));std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	type completed struct {
		label string
		base  int64
		x     int64
		rows  [2]int64
		width uint8
	}
	construct := func(s string, x int64) completed {
		n := x % 31
		p := completed{base: 7}
		seed := n
		if n < 0 {
			seed += 3
			p.x = seed + p.base
			p.label = s + "negative"
			p.rows = [2]int64{p.x, seed}
			p.width = 255
			p.width++
			return p
		}
		p.x = seed + 1
		p.label = s + "positive"
		p.rows = [2]int64{seed, p.x}
		p.width = 12
		p.x += 2
		p.label += "!"
		p.rows[1] += p.x
		return p
	}
	var input, want strings.Builder
	values := []int64{-1 << 63, 1<<63 - 1}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	lengths := []int{0, 1, 15, 16, 22, 23, 31, 32, 63, 64, 255, 256, 4096}
	for i, x := range values {
		n := lengths[i%len(lengths)]
		fmt.Fprintln(&input, x, n)
		bytes := make([]byte, n)
		for j := range bytes {
			bytes[j] = byte(uint64(x) + uint64(j))
		}
		p := construct(string(bytes), x)
		for _, v := range []completed{p, construct(string(bytes)+"!", x), p} {
			fmt.Fprintf(&want, "%x %d %d %d %d %d ", []byte(v.label), v.base, v.x, v.rows[0], v.rows[1], v.width)
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): branch-local completion, exact bytes and independent owning copies match handwritten Go across separate objects")
}
