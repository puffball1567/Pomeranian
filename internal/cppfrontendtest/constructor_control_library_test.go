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

func TestCPPFrontendConstructorControlLibrary(t *testing.T) {
	const source = `class Text{
 data:string;size:int64;rows:[2]int64;
 constructor(s:string,x:int64){
  if(x<0){
   let suffix="";while(len(suffix)<3){suffix+="!";}
   const data=s+suffix;
   if(x%2==0){this.data=data+"\0";this.size=len(this.data);this.rows=[this.size,x];}
   else{const data=s+suffix+"\xff";this.data=data;this.size=len(this.data);this.rows=[x,this.size];}
   this.data+="?";this.size+=1;this.rows[0]+=this.size;
  }else{
   const data=s+"+";
   {if(x==0){this.data=data+"zero";this.size=len(this.data);this.rows=[0,this.size];}
    else{this.data=data+"positive";this.size=len(this.data);this.rows=[this.size,x];}}
  }
  if(x==0){return;}
  this.data+=".";this.size+=1;
 }
}
export function Make(text:string,x:int64):Text{return new Text(text,x);}
export function Change(p:Text,x:int64):Text{return new Text(p.data+formatInteger(x),x);}
export function Original(p:Text):Text{return p;}`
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
static void Print(const sample::types::functions::Make::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.data)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.size<<' '<<p.rows[0]<<' '<<p.rows[1]<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){std::string s;for(std::size_t i=0;i<n;i++)s.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));auto p=sample::Make(s,x);auto saved=sample::Original(p);auto changed=sample::Change(p,x);p.data="changed";p.size=0;p.rows[0]=0;Print(saved);Print(changed);Print(sample::Original(saved));std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	type text struct {
		data string
		size int64
		rows [2]int64
	}
	construct := func(s string, x int64) text {
		var p text
		if x < 0 {
			suffix := ""
			for len(suffix) < 3 {
				suffix += "!"
			}
			if x%2 == 0 {
				p.data = s + suffix + "\x00"
				p.size = int64(len(p.data))
				p.rows = [2]int64{p.size, x}
			} else {
				p.data = s + suffix + "\xff"
				p.size = int64(len(p.data))
				p.rows = [2]int64{x, p.size}
			}
			p.data += "?"
			p.size++
			p.rows[0] += p.size
		} else {
			if x == 0 {
				p.data = s + "+zero"
				p.size = int64(len(p.data))
				p.rows = [2]int64{0, p.size}
			} else {
				p.data = s + "+positive"
				p.size = int64(len(p.data))
				p.rows = [2]int64{p.size, x}
			}
		}
		if x != 0 {
			p.data += "."
			p.size++
		}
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
		for _, v := range []text{p, construct(p.data+strconv.FormatInt(x, 10), x), p} {
			fmt.Fprintf(&want, "%x %d %d %d ", []byte(v.data), v.size, v.rows[0], v.rows[1])
		}
		want.WriteByte('\n')
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): nested constructor decisions and local loops match handwritten Go across separate objects")
}
