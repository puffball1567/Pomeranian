package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassPropertiesLibrary(t *testing.T) {
	source := classPropertiesDeclarations + `
export function Make(text:string,x:int64):Payload{return new Payload(text,[text+"left",text+"right"],{count:x%31,text:text+"meta"},Point.Make(x%31),Plus);}
export function Text(box:Payload):string{return box.text;}
export function Rows(box:Payload):[2]string{return box.rows;}
export function InfoCopy(box:Payload):Info{return box.info;}
export function Update(box:Payload):Payload{box.text+="copy";box.info.count++;return box;}
export function Read(box:Payload):int64{return box.Score();}`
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
		base := makePropertyPayload(s, [2]string{s + "left", s + "right"}, x%31, s+"meta", makePropertyPoint(x%31, x%31+1), func(v int64) int64 { return v + 2 }, 3)
		updated := base
		updated.text += "copy"
		updated.count++
		for _, p := range []propertyPayload{base, updated, base} {
			fmt.Fprintf(&want, "%x %x %x %x %d %d ", []byte(p.text), []byte(p.rows[0]), []byte(p.rows[1]), []byte(p.info), p.count, p.score())
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): constructor properties retain owning bytes and detached copies across separate native objects")
}
