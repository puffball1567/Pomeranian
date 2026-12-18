package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassStaticLibrary(t *testing.T) {
	source := classStaticDeclarations + `
export function Make(text:string,x:int64):Point{return Factory.Build(x%31,text);}
export function Rows(p:Point):[2]string{return Factory.Rows(p.text);}
export function InfoCopy(p:Point):Info{return Factory.Info(p.text);}
export function Update(p:Point):Point{p.value+=5;return p;}
export function Read(p:Point):int64{return Math.Pick(p);}
export function Apply(n:int64):int64{const fn:Fn=Alias.Pick;return fn(n);}`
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
static void Print(const sample::types::functions::Make::Result& p){Hex(p.text);const auto rows=sample::Rows(p);Hex(rows[0]);Hex(rows[1]);const auto info=sample::InfoCopy(p);Hex(info.text);std::cout<<info.count<<' '<<sample::Read(p)<<' '<<sample::Apply(p.id)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=p;auto rows=sample::Rows(p);auto info=sample::InfoCopy(p);rows[0]="changed";info.text="changed";info.count++;auto updated=sample::Update(p);Print(saved);Print(updated);Print(saved);std::cout<<'\n';}}`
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
		id := x % 31
		for _, change := range []int64{0, 5, 0} {
			total := 2*id + 2 + int64(len(s)) + change
			fmt.Fprintf(&want, "%x %x %x %x %d %d %d ", []byte(s), []byte(s+"left"), []byte(s+"right"), []byte(s+"meta"), 3, total, id+1)
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): qualified static factories and overload wrappers preserve exact owning bytes across separately compiled objects")
}
