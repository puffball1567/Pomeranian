package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassConstantsLibrary(t *testing.T) {
	source := classConstantsDeclarations + `
export function Text(text:string):string{return Alias.label+text;}
export function Rows(x:int64):[Alias.width]int64{let rows=Alias.rows;rows[0]+=x%31;return rows;}
export function Detail(text:string,x:int64):Info{let info=Config.info;info.text+=text;info.rows[1]+=x%31;return info;}
export function Read(x:int64):int64{return new Config(x%31).total+Config.Read();}`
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
static void Print(const std::string& s,std::int64_t x){Hex(sample::Text(s));auto rows=sample::Rows(x);auto info=sample::Detail(s,x);Hex(info.text);std::cout<<rows[0]<<' '<<rows[1]<<' '<<rows[2]<<' '<<info.rows[0]<<' '<<info.rows[1]<<' '<<info.rows[2]<<' '<<info.count<<' '<<sample::Read(x)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto rows=sample::Rows(x);auto saved=rows;auto info=sample::Detail(s,x);rows[0]=999;info.text="changed";info.rows[1]=999;Print(s,x);Print(s+"!",x);Print(s,x);std::cout<<saved[0]<<' '<<saved[1]<<' '<<saved[2]<<'\n';}}`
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
			fmt.Fprintf(&want, "%x %x %d %d %d %d %d %d %d %d ", []byte(label+s), []byte(label+"meta"+s), 3+x%31, -7, 9, 3, -7+x%31, 9, 3, x%31+5+9+255)
		}
		fmt.Fprintf(&want, "%d %d %d\n", 3+x%31, -7, 9)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): class constant wrappers preserve exact owning bytes, fixed shapes and independent copies across separately compiled objects")
}
