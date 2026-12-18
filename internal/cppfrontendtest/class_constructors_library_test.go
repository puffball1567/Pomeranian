package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const constructorLibrarySource = `class Text {data:string;constructor(s:string,suffix:string="\0\xff"){this.data=s;this.data+=suffix;}}
class Packet {
 text:Text;values:[2]int64=[0,7];
 constructor(s:string,x:int64){this.text=new Text(s);this.values[0]=x;if(x<0){this.values[1]=-7;}else{this.values[1]=7;}}
}
export function Make(text:string,x:int64):Packet{return new Packet(text,x);}
export function Change(p:Packet,x:int64):Packet{return new Packet(p.text.data+formatInteger(x),x);}
export function Original(p:Packet):Packet{return p;}`

func TestCPPFrontendClassConstructorsLibrary(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), constructorLibrarySource)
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
static void Print(const sample::types::functions::Make::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.text.data)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.values[0]<<' '<<p.values[1]<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=sample::Original(p);auto changed=sample::Change(p,x);p.text.data="changed";p.values[0]=0;Print(saved);Print(changed);Print(sample::Original(saved));std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	type packet struct {
		text   string
		values [2]int64
	}
	construct := func(s string, x int64) packet {
		p := packet{s + "\x00\xff", [2]int64{0, 7}}
		p.values[0] = x
		if x < 0 {
			p.values[1] = -7
		}
		return p
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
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
		for _, v := range []packet{p, construct(p.text+strconv.FormatInt(x, 10), x), p} {
			fmt.Fprintf(&want, "%x %d %d ", []byte(v.text), v.values[0], v.values[1])
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): explicit class constructors and public structural copies match handwritten Go byte-for-byte through separate native objects")
}
