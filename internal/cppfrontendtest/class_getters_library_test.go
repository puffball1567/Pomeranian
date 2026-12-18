package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassGettersLibrary(t *testing.T) {
	source := classGettersDeclarations + `
export function Make(text:string,x:int64):Packet{return new Packet(x%31,text,[text+"left",text+"right"],{count:3,text:text+"meta"},x<0?Minus:Plus);}
export function Label(p:Packet):string{return p.label;}
export function Values(p:Packet):[2]string{return p.values;}
export function Detail(p:Packet):Info{return p.detail;}
export function Read(p:Packet):int64{return p.total;}`
	data, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diag)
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
static void Print(const sample::types::functions::Make::Result& p){auto label=sample::Label(p);auto rows=sample::Values(p);auto info=sample::Detail(p);Hex(label);Hex(rows[0]);Hex(rows[1]);Hex(info.text);std::cout<<info.count<<' '<<sample::Read(p)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=p;auto label=sample::Label(p);auto rows=sample::Values(p);auto info=sample::Detail(p);label="changed";rows[0]="changed";info.text="changed";p.text="changed";p.rows[0]="changed";p.info.text="changed";Print(saved);Print(sample::Make(s+"!",x));Print(saved);std::cout<<'\n';}}`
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
		call := func(v int64) int64 { return v + 3 }
		if x < 0 {
			call = func(v int64) int64 { return v - 2 }
		}
		for _, s := range []string{string(bytes), string(bytes) + "!", string(bytes)} {
			p := getterPacket{x % 31, s, [2]string{s + "left", s + "right"}, 3, s + "meta", call}
			fmt.Fprintf(&want, "%x %x %x %x %d %d ", []byte(p.text+"!"), []byte(p.rows[0]), []byte(p.rows[1]), []byte(p.info), p.count, p.total())
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): getter wrappers return exact owning bytes and independent aggregate copies across separately compiled objects")
}
