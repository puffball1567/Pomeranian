package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassReadonlyLibrary(t *testing.T) {
	source := classReadonlyDeclarations + `
export function Make(text:string,x:int64):Bundle{return new Bundle(text,[text+"left",text+"right"],{count:3,text:text+"meta"},new Leaf(x%31,2),x<0?Minus:Plus);}
export function Text(box:Bundle):string{return box.text;}
export function Rows(box:Bundle):[2]string{return box.rows;}
export function InfoCopy(box:Bundle):Info{return box.info;}
export function Update(box:Bundle):Bundle{box.value+=5;return box;}
export function Read(box:Bundle):int64{return box.total;}`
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
static void Print(const sample::types::functions::Make::Result& p){Hex(sample::Text(p));const auto rows=sample::Rows(p);Hex(rows[0]);Hex(rows[1]);const auto info=sample::InfoCopy(p);Hex(info.text);std::cout<<info.count<<' '<<sample::Read(p)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=p;auto text=sample::Text(p);auto rows=sample::Rows(p);auto info=sample::InfoCopy(p);text="changed";rows[0]="changed";info.text="changed";info.count++;auto updated=sample::Update(p);Print(saved);Print(updated);Print(saved);std::cout<<'\n';}}`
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
		s := string(bytes)
		call := func(v int64) int64 { return v + 3 }
		if x < 0 {
			call = func(v int64) int64 { return v - 2 }
		}
		for _, value := range []int64{3, 8, 3} {
			p := readonlyBox{s, [2]string{s + "left", s + "right"}, 3, s + "meta", x % 31, 2, call, 7, value}
			fmt.Fprintf(&want, "%x %x %x %x %d %d ", []byte(p.text), []byte(p.rows[0]), []byte(p.rows[1]), []byte(p.info), p.count, p.total())
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): readonly source wrappers preserve owning bytes and detached copies across separately compiled objects")
}
