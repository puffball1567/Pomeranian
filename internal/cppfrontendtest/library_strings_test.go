package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const stringLibrarySource = `type Text=string;
type Pair=[2]Text;
function Decorate(s:Text):Text{return "<"+s+">";}
export function Transform(s:Text):Text{s+="!";return Decorate(s);}
export function PairValue(a:Pair):Pair{const saved=a;a[0]+=a[1];a[1]=saved[0];return a;}
export function Nested(a:[2]Pair):[2]Pair{a[0][0]+="!";a[1][1]=a[0][1];return a;}
export function Empty(a:[0]Text):[0]Text{return a;}
export function Discard(s:Text):void{let copy=s;copy+="!";}
export function WithDefault(s:Text="default"):Text{return Decorate(s);}
export function DefaultResult():Text{return WithDefault();}
export const Identity=(s:Text):Text=>s;
export c function Count(x:int64):int64{return x+1;}`

// Include the generated header first: its public types must be self-contained.
const stringLibraryClient = `#include "library.hpp"
#include "c_api.h"
#include <iostream>
#include <utility>
static void print(const std::string& s){constexpr char hex[]="0123456789abcdef";for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];std::cout<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){
 std::string input;for(std::size_t i=0;i<n;i++)input.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));
 const auto saved=input;
 auto text=sample::Transform(input);
 std::array<std::string,2> pair{input,std::string("\0\xff",2)};
 auto result=sample::PairValue(pair);
 auto nested=sample::Nested({{pair,pair}});
 auto independent=result;independent[0]="modified";
 sample::Discard(input);
 print(input);print(text);print(pair[0]);print(pair[1]);print(result[0]);print(result[1]);
 for(const auto& row:nested)for(const auto& s:row)print(s);
 print(sample::Transform(std::string(saved)));print(sample::WithDefault(input));print(sample::DefaultResult());
 auto moved=sample::Identity(std::move(input));print(moved);
 // Only reuse moved-from storage after assigning a new value.
 input="reassigned";print(input);print(sample::Identity(""));
 std::cout<<sample::Empty({}).size()<<' '<<Count(x)<<'\n';
}}`

func TestCPPFrontendLibraryStringsDifferential(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), stringLibrarySource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != kir.MemoryHosted {
		t.Fatalf("hosted library metadata: %v", err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cHeader, err := kir.EmitCABIHeader(m)
	if err != nil || strings.Contains(string(cHeader), "Transform") || strings.Contains(string(cHeader), "string") {
		t.Fatalf("native string API leaked into C header: %v %s", err, cHeader)
	}
	if !strings.Contains(string(a.Header), "#include <string>") || strings.Contains(string(a.Header), "Decorate") || strings.Contains(string(a.Header), "kir_") {
		t.Fatalf("invalid public header: %s", a.Header)
	}
	dir := t.TempDir()
	for name, content := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "c_api.h": cHeader, "client.cpp": []byte(stringLibraryClient)} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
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
		s := string(bytes)
		pair := [2]string{s, "\x00\xff"}
		result := pair
		result[0] += result[1]
		result[1] = pair[0]
		nested := [2][2]string{pair, pair}
		nested[0][0] += "!"
		nested[1][1] = nested[0][1]
		for _, text := range []string{s, "<" + s + "!>", pair[0], pair[1], result[0], result[1], nested[0][0], nested[0][1], nested[1][0], nested[1][1], "<" + s + "!>", "<" + s + ">", "<default>", s, "reassigned", ""} {
			fmt.Fprintf(&want, "%x ", []byte(text))
		}
		fmt.Fprintf(&want, "0 %d\n", x+1)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs, 16 full byte-string observations each, compared to handwritten Go in the native matrix (see per-mode pass/skip results) through separately compiled native API")
}

func TestCPPFrontendLibraryStringsRejections(t *testing.T) {
	for _, source := range []string{
		`export c function Bad():string{return "bad";}`,
		`export c function Bad(s:string):void{}`,
		`export c function Bad():[1]string{return ["bad"];}`,
		`export c function Bad(s:[0]string):void{}`,
		`export c function Bad(s:[2][1]string):void{}`,
		`export c function Bad(s:{text:string}):void{}`,
		`export c function Bad(s:[1]{text:string}):void{}`,
		`export c function Bad(s:()=>string):void{}`,
	} {
		out, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid library accepted: %s", source)
		}
	}
}

func TestCPPFrontendLibraryStringsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{
		{stringLibrarySource, false},
		{`export c function Bad(s:string):void{}`, true},
		{`export c function Bad(s:[1]{text:string}):void{}`, true},
	}, true)
}
