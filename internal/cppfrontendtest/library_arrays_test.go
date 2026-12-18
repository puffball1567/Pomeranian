package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const arrayLibrarySource = `type Triple=int64[3];
export function Transform(a:Triple):Triple{a[0]+=1;a[1]*=3;a[2]-=2;return a;}
export function Nested(a:uint8[2][2]):uint8[2][2]{a[0][0]+=1;a[1][1]+=2;return a;}
export function Flags(a:boolean[2]):boolean[2]{a[0]=!a[0];return a;}
export function Empty(a:int64[0]):int64[0]{return a;}
export function WithDefault(a:Triple=[1,2,3]):Triple{return Transform(a);}
export function DefaultResult():int64{return WithDefault()[1];}
export function Bytes(a:uint8[3]):uint8[3]{return stringToBytes<3>(slice(stringFromBytes(a),1,3)+"!");}
export c function ScalarAPI(x:int64):int64{return x;}`

func TestCPPFrontendLibraryArraysDifferential(t *testing.T) {
	checkArrayLibraryDifferential(t, arrayLibrarySource)
}

func checkArrayLibraryDifferential(t *testing.T, source string) {
	t.Helper()
	data, d, e := invokeLibrary(t, buildFrontend(t), source)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	m, e := kir.Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	artifact, e := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if e != nil {
		t.Fatal(e)
	}
	cHeader, e := kir.EmitCABIHeader(m)
	if e != nil || strings.Contains(string(cHeader), "Transform") {
		t.Fatalf("array leaked to C ABI: %v", e)
	}
	dir := t.TempDir()
	cpp := filepath.Join(dir, "library.cpp")
	client := filepath.Join(dir, "client.cpp")
	for path, data := range map[string][]byte{cpp: artifact.Source, filepath.Join(dir, "library.hpp"): artifact.Header, client: []byte(`#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x){std::array<std::int64_t,3> original{x,x,x};auto a=sample::Transform(original);auto copy=a;copy[0]=0;auto n=sample::Nested({{{255,0},{0,255}}});auto b=sample::Flags({true,false});auto bytes=sample::Bytes({0,static_cast<std::uint8_t>(x),255});std::cout<<original[0]<<' '<<a[0]<<' '<<a[1]<<' '<<a[2]<<' '<<unsigned(n[0][0])<<' '<<unsigned(n[1][1])<<' '<<b[0]<<' '<<b[1]<<' '<<sample::Empty({}).size()<<' '<<sample::DefaultResult()<<' '<<unsigned(bytes[0])<<' '<<unsigned(bytes[1])<<' '<<unsigned(bytes[2])<<'\n';}}`)} {
		if e := os.WriteFile(path, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		a := [3]int64{x, x, x}
		a[0]++
		a[1] *= 3
		a[2] -= 2
		fmt.Fprintln(&input, x)
		text := string([]byte{0, byte(x), 255})
		bytes := []byte(text[1:] + "!")
		fmt.Fprintf(&want, "%d %d %d %d 0 1 0 0 0 6 %d %d %d\n", x, a[0], a[1], a[2], bytes[0], bytes[1], bytes[2])
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "client")
		out, e := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie", cpp, client, "-o", binary).CombinedOutput()
		if e != nil {
			t.Fatalf("compile: %v %s", e, out)
		}
		cmd := exec.Command(binary)
		cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0")
		cmd.Stdin = strings.NewReader(input.String())
		out, e = cmd.CombinedOutput()
		if e != nil || string(out) != want.String() {
			t.Fatalf("array ABI mismatch: %v %s", e, out)
		}
	}
	t.Log("203 inputs match handwritten Go through separate C++ array API at O0/O2 with ASan/UBSan")
}

func TestCPPFrontendLibraryArraysRejections(t *testing.T) {
	for _, source := range []string{
		`export c function Bad(a:[1]int64):int64{return a[0];}`,
		`export c function Bad():[1]int64{return [1];}`,
		`export c function Bad(a:[1]{x:int64}):void{}`,
		`export c function Bad(a:[1](x:int64)=>int64):void{}`,
		`export c function Bad():[1]{x:int64}{return [{x:1}];}`,
		`export function Bad(a:[4097]int64):void{}`,
	} {
		out, d, e := invokeLibrary(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid public array: %s", source)
		}
	}
}
