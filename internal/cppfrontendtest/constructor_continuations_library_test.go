package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorContinuationsLibrary(t *testing.T) {
	source := constructorContinuationsDeclarations + `
export function Make(text:string,x:int64):Forward{return new Forward(x%31,text);}
export function Original(p:Forward):Forward{return p;}
export function Read(p:Forward):int64{return p.Total();}`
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
static void Print(const sample::types::functions::Make::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.label)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.base<<' '<<p.x<<' '<<p.rows[0]<<' '<<p.rows[1]<<' '<<static_cast<unsigned>(p.byte)<<' '<<sample::Read(p)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=sample::Original(p);p.label="changed";p.x=999;p.rows[0]=999;Print(saved);Print(sample::Make(s+"!",x));Print(sample::Original(saved));std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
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
		p := constructContinuationForward(x%31, string(bytes))
		for _, v := range []continuationForward{p, constructContinuationForward(x%31, string(bytes)+"!"), p} {
			total := v.base + v.x + int64(len(v.label)) + v.rows[0] + v.rows[1] + v.call(1) + int64(v.width)
			fmt.Fprintf(&want, "%x %d %d %d %d %d %d ", []byte(v.label), v.base, v.x, v.rows[0], v.rows[1], v.width, total)
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): mixed completion/continuation, exact bytes, callback fields and independent copies match handwritten Go across separate objects")
}
