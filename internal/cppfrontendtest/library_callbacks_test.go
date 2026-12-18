package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const callbackLibrarySource = `type Callback=(x:int64)=>int64;
type Factory=()=>Callback;
type Text=(s:string)=>string;
type Pair=[2]string;
function Inc(x:int64):int64{return x+1;}
function Twice(x:int64):int64{return x*2;}
function Decorate(s:string):string{return "["+s+"]";}
function Ignore(x:int64):void{}
export function Apply(x:int64,f:Callback=null):int64{if(f===null){return x;}return f(x);}
export function DefaultApply(x:int64):int64{return Apply(x);}
export function Select(flag:boolean):Callback{return flag?Inc:Twice;}
export function Table():[3]Callback{return [Inc,Twice,null];}
export function Transform(a:[3]int64,f:Callback):[3]int64{return map(a,f);}
export function Relay(x:int64,f:Factory):int64{return f()(x);}
export function Identity(f:Callback):Callback{return f;}
export function Higher(f:(g:Callback)=>Callback,g:Callback):Callback{return f(g);}
export function TextApply(s:string,f:Text):string{return f("<"+s+">");}
export function TextFunction():Text{return Decorate;}
export function TextArray(a:Pair,f:(p:Pair)=>Pair):Pair{return f(a);}
export function Notify(x:int64,f:(v:int64)=>void):void{f(x);}
export function Sink():(v:int64)=>void{return Ignore;}
export function Empty(a:[0]Text):[0]Text{return a;}
export const Arrow=(x:int64,f:Callback):int64=>f(x);
export c function Scalar(x:int64):int64{return x;}`

const callbackLibraryClient = `#include "library.hpp"
#include "c_api.h"
#include <iostream>
#include <utility>
using Callback=std::int64_t(*)(std::int64_t) noexcept;
static_assert(std::is_same_v<decltype(sample::Select(true)),Callback>);
static_assert(noexcept(sample::Apply(0,nullptr)));
static std::int64_t Flip(std::int64_t x) noexcept{return x^85;}
static Callback Factory() noexcept{return Flip;}
static Callback Identity(Callback f) noexcept{return f;}
static std::string Text(std::string s) noexcept{s+="!";return s;}
static std::array<std::string,2> Pair(std::array<std::string,2> a) noexcept{std::swap(a[0],a[1]);a[1]+="!";return a;}
static std::int64_t observed=0;
static void Sink(std::int64_t x) noexcept{observed=x;}
static void Print(const std::string& s){constexpr char hex[]="0123456789abcdef";for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];std::cout<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){
 const auto saved=sample::Select(x<0); // Remains callable after its producing frame returns.
 const auto table=sample::Table();
 const auto mapped=sample::Transform({x,0,7},Flip);
 sample::Notify(x,Sink);sample::Sink()(x);
 std::cout<<sample::Apply(x,Flip)<<' '<<sample::Apply(x,nullptr)<<' '<<sample::DefaultApply(x)<<' '
 <<saved(x)<<' '<<table[0](x)<<' '<<table[1](x)<<' '<<(table[2]==nullptr)<<' '
 <<mapped[0]<<' '<<mapped[1]<<' '<<mapped[2]<<' '<<sample::Relay(x,Factory)<<' '
 <<sample::Identity(Flip)(x)<<' '<<(sample::Identity(nullptr)==nullptr)<<' '
 <<sample::Higher(Identity,Flip)(x)<<' '<<observed<<' '<<sample::Arrow(x,Flip)<<' '<<Scalar(x)<<' ';
 std::string text;for(std::size_t i=0;i<n;i++)text.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));
 const std::array<std::string,2> pair{text,std::string("\0\xff",2)};
 const auto result=sample::TextArray(pair,Pair);
 const auto callback=sample::TextFunction();
 Print(sample::TextApply(text,Text));Print(callback(text));Print(text);
 Print(pair[0]);Print(pair[1]);Print(result[0]);Print(result[1]);
 std::cout<<sample::Empty({}).size()<<'\n';
}}`

func callbackLibraryArtifact(t *testing.T) kir.LibraryArtifact {
	t.Helper()
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), callbackLibrarySource)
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
	return a
}

func TestCPPFrontendLibraryCallbacksDifferential(t *testing.T) {
	a := callbackLibraryArtifact(t)
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(callbackLibraryClient), "c_api.h": []byte("extern \"C\" std::int64_t Scalar(std::int64_t) noexcept;\n")} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	lengths := []int{0, 1, 15, 16, 22, 23, 31, 32, 63, 64, 255, 256, 4096}
	flip := func(x int64) int64 { return x ^ 85 }
	inc := func(x int64) int64 { return x + 1 }
	twice := func(x int64) int64 { return x * 2 }
	for i, x := range values {
		n := lengths[i%len(lengths)]
		fmt.Fprintln(&input, x, n)
		selected := twice
		if x < 0 {
			selected = inc
		}
		// Independent native-API oracle written in Go, including owning string copies.
		for _, v := range []int64{flip(x), x, x, selected(x), inc(x), twice(x), 1, flip(x), flip(0), flip(7), flip(x), flip(x), 1, flip(x), x, flip(x), x} {
			fmt.Fprintf(&want, "%d ", v)
		}
		bytes := make([]byte, n)
		for j := range bytes {
			bytes[j] = byte(uint64(x) + uint64(j))
		}
		text := string(bytes)
		pair := [2]string{text, "\x00\xff"}
		result := pair
		result[0], result[1] = result[1], result[0]
		result[1] += "!"
		for _, s := range []string{"<" + text + ">!", "[" + text + "]", text, pair[0], pair[1], result[0], result[1]} {
			fmt.Fprintf(&want, "%x ", []byte(s))
		}
		fmt.Fprintln(&want, 0)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): native callbacks, returned callbacks, callback arrays, higher-order callbacks, void sinks and exact byte-string copies match handwritten Go")
}
