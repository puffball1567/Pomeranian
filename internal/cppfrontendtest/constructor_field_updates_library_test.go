package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorFieldUpdatesLibrary(t *testing.T) {
	source := constructorFieldUpdatesDeclarations + `
export function Make(text:string,x:int64):Updated{return new Updated(x%31,text);}
export function Original(p:Updated):Updated{return p;}
export function Read(p:Updated):int64{return p.Total();}`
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
static void Hex(const std::string& s){constexpr char h[]="0123456789abcdef";for(unsigned char c:s)std::cout<<h[c>>4]<<h[c&15];std::cout<<' ';}
static void Print(const sample::types::functions::Make::Result& p){Hex(p.text);Hex(p.label);Hex(p.rows[0]);Hex(p.rows[1]);Hex(p.info.text);std::cout<<p.info.count<<' '<<static_cast<unsigned>(p.byte)<<' '<<p.flag<<' '<<p.x<<' '<<p.y<<' '<<sample::Read(p)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=sample::Original(p);p.text="changed";p.rows[0]="changed";p.info.text="changed";p.byte=0;p.x=999;Print(saved);Print(sample::Make(s+"!",x));Print(sample::Original(saved));std::cout<<'\n';}}`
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
		p := constructUpdatedPacket(x%31, string(bytes))
		for _, v := range []updatedPacket{p, constructUpdatedPacket(x%31, string(bytes)+"!"), p} {
			flag := 0
			if v.flag {
				flag = 1
			}
			fmt.Fprintf(&want, "%x %x %x %x %x %d %d %d %d %d %d ", []byte(v.text), []byte(v.label), []byte(v.rows[0]), []byte(v.rows[1]), []byte(v.info), v.count, v.width, flag, v.x, v.y, v.total())
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): mixed fresh initialization and existing-field writes, exact bytes, callback fields and independent copies match handwritten Go across separate objects")
}
