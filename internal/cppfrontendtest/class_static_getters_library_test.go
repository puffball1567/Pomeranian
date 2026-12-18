package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassStaticGettersLibrary(t *testing.T) {
	source := classStaticGettersDeclarations + `
export function Label(text:string):string{return Catalog.label+text;}
export function Rows(text:string):[2]string{let rows=Catalog.rows;rows[0]+=text;return rows;}
export function Detail(text:string):Info{let info=Catalog.info;info.text+=text;return info;}
export function PointValue(text:string):Point{let point=Catalog.point;point.text+=text;return point;}
export function Read(p:Point):int64{return p.total;}
export function Call(x:int64):int64{return Catalog.action(x);}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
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
static void Print(const std::string& s,std::int64_t x){Hex(sample::Label(s));auto rows=sample::Rows(s);auto info=sample::Detail(s);auto point=sample::PointValue(s);Hex(rows[0]);Hex(rows[1]);Hex(info.text);Hex(point.text);std::cout<<info.count<<' '<<sample::Read(point)<<' '<<sample::Call(x)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto rows=sample::Rows(s);auto saved=rows;auto info=sample::Detail(s);auto point=sample::PointValue(s);rows[0]="changed";info.text="changed";point.text="changed";Print(s,x);Print(s+"!",x);Print(s,x);Hex(saved[0]);Hex(saved[1]);std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	values := []int64{-1 << 63, 1<<63 - 1}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	lengths := []int{0, 1, 15, 16, 22, 23, 31, 32, 63, 64, 255, 256, 4096}
	label := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff"
	var input, want strings.Builder
	for i, x := range values {
		n := lengths[i%len(lengths)]
		fmt.Fprintln(&input, x, n)
		bytes := make([]byte, n)
		for j := range bytes {
			bytes[j] = byte(uint64(x) + uint64(j))
		}
		for _, s := range []string{string(bytes), string(bytes) + "!", string(bytes)} {
			fmt.Fprintf(&want, "%x %x %x %x %x %d %d %d ", []byte(label+s), []byte(label+"left"+s), []byte(label+"right"), []byte(label+"meta"+s), []byte(label+s), 3, 7+len(label+s), x+3)
		}
		fmt.Fprintf(&want, "%x %x \n", []byte(label+"left"+string(bytes)), []byte(label+"right"))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): static accessor wrappers preserve owning binary bytes and independent values across separately compiled objects")
}
