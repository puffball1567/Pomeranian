package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const recordLibrarySource = `type Packet={name:string; samples:[3]int64; meta:{active:boolean;code:uint8}};
type Callback=(x:int64)=>int64;
type Handler={call:Callback;note:string};
function Inc(x:int64):int64{return x+1;}
function Hidden():int64{const p={secret:42};return p.secret;}
export function Transform(p:Packet):Packet{p.name+="!";p.samples[0]+=1;p.samples[2]*=2;p.meta.active=!p.meta.active;p.meta.code+=1;return p;}
export function Batch(a:[2]Packet):[2]Packet{a[0]=Transform(a[0]);a[1].name+=a[0].name;return a;}
export function Nested(a:[2][1]Packet):[2][1]Packet{a[1][0]=Transform(a[0][0]);return a;}
export function Wrap(a:{rows:[2]Packet;flag:boolean}):{rows:[2]Packet;flag:boolean}{a.rows=Batch(a.rows);a.flag=!a.flag;return a;}
export function Empty(a:[0]Packet):[0]Packet{return a;}
export function Unit(a:{}):{}{return a;}
export function Use(h:Handler,x:int64):int64{return h.call(x);}
export function Install(h:Handler):Handler{h.call=Inc;h.note+="!";return h;}
export function Consume(p:Packet):void{p.name+="discarded";}
export function Default(p:{value:int64}={value:7}):{value:int64}{p.value+=1;return p;}
export function DefaultResult():{value:int64}{return Default();}
export const Arrow=(p:Packet):Packet=>Transform(p);
export c function Scalar(x:int64):int64{return x;}`

const recordLibraryClient = `#include "library.hpp"
#include "c_api.h"
#include <iostream>
#include <utility>
using Packet=sample::types::functions::Transform::Parameter0;
using Handler=sample::types::functions::Install::Parameter0;
static_assert(std::is_same_v<Packet,sample::types::functions::Transform::Result>);
static_assert(std::is_same_v<Packet,sample::types::functions::Arrow::Result>);
static_assert(std::is_same_v<Handler,sample::types::functions::Use::Parameter0>);
static_assert(noexcept(sample::Transform(Packet{})));
static std::int64_t Flip(std::int64_t x) noexcept{return x^85;}
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];std::cout<<' ';}
static void Print(const Packet& p){Text(p.name);std::cout<<p.samples[0]<<' '<<p.samples[1]<<' '<<p.samples[2]<<' '<<p.meta.active<<' '<<unsigned(p.meta.code)<<' ';}
int main(){std::int64_t x;std::size_t n;while(std::cin>>x>>n){
 Packet input{};for(std::size_t i=0;i<n;i++)input.name.push_back(static_cast<char>((static_cast<std::uint64_t>(x)+i)&255));
 input.samples={x,0,x};input.meta.active=x<0;input.meta.code=static_cast<std::uint8_t>(x);
 const auto saved=input;
 const auto result=sample::Transform(input);
 const auto batch=sample::Batch({input,input});
 const auto nested=sample::Nested({{{input},{input}}});
 sample::types::functions::Wrap::Parameter0 wrapper{};wrapper.rows={input,input};wrapper.flag=x>0;
 const auto wrapped=sample::Wrap(wrapper);
 auto independent=result;independent.name="modified";independent.samples[0]=0;
 Print(input);Print(result);for(const auto& p:batch)Print(p);for(const auto& row:nested)Print(row[0]);for(const auto& p:wrapped.rows)Print(p);
 Print(sample::Arrow(Packet(input)));
 Print(sample::Transform(Packet{.meta=input.meta,.name=std::move(input.name),.samples=input.samples}));
 // Restore the record after transferring its string into the by-value argument.
 input=saved;Print(input);
 Handler handler{};handler.call=Flip;handler.note=saved.name;
 const auto installed=sample::Install(handler);
 Text(handler.note);Text(installed.note);
 sample::Consume(saved);
 std::cout<<sample::Use(handler,x)<<' '<<installed.call(x)<<' '<<wrapped.flag<<' '<<(input==saved)<<' '
 <<sample::Empty({}).size()<<' '<<(sample::Unit({})==sample::Unit({}))<<' '<<sample::DefaultResult().value<<' '<<Scalar(x)<<'\n';
}}`

func recordLibraryArtifact(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	data, d, err := invokeLibrary(t, buildFrontend(t), recordLibrarySource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "secret") || strings.Contains(string(a.Header), "kir_records") || strings.Contains(string(a.Header), " F0") {
		t.Fatal("private record layout leaked into header")
	}
	if strings.Contains(string(header), "Transform") || strings.Contains(string(header), "Packet") {
		t.Fatal("native records escaped into C ABI header")
	}
	return a, header
}

func TestCPPFrontendLibraryRecordsDifferential(t *testing.T) {
	a, header := recordLibraryArtifact(t)
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "c_api.h": header, "client.cpp": []byte(recordLibraryClient)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	type packet struct {
		name    string
		samples [3]int64
		active  bool
		code    uint8
	}
	transform := func(p packet) packet {
		p.name += "!"
		p.samples[0]++
		p.samples[2] *= 2
		p.active = !p.active
		p.code++
		return p
	}
	batch := func(a [2]packet) [2]packet { a[0] = transform(a[0]); a[1].name += a[0].name; return a }
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	lengths := []int{0, 1, 15, 16, 22, 23, 31, 32, 63, 64, 255, 256, 4096}
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for i, x := range values {
		n := lengths[i%len(lengths)]
		fmt.Fprintln(&input, x, n)
		bytes := make([]byte, n)
		for j := range bytes {
			bytes[j] = byte(uint64(x) + uint64(j))
		}
		p := packet{string(bytes), [3]int64{x, 0, x}, x < 0, uint8(x)}
		result := transform(p)
		pair := batch([2]packet{p, p})
		for _, v := range []packet{p, result, pair[0], pair[1], p, result, pair[0], pair[1], result, result, p} {
			fmt.Fprintf(&want, "%x %d %d %d %d %d ", []byte(v.name), v.samples[0], v.samples[1], v.samples[2], flag(v.active), v.code)
		}
		fmt.Fprintf(&want, "%x %x %d %d %d 1 0 1 8 %d\n", []byte(p.name), []byte(p.name+"!"), x^85, x+1, flag(!(x > 0)), x)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results): eleven record observations and two callback-record strings per input match independently written Go through separate native objects")
}
