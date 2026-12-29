package cppfrontendtest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
)

const memoryLibrarySource = librarySource + `
export c function MemoryAPI(x:boolean):boolean{return !x;}
export function MemoryArray(x:[2][2]uint8):[2][2]uint8{x[0][1]+=1;return x;}`

const cabiLibrarySource = `function Helper(x:int64):int64{return x+1;}
export c function kirTestAdd(x:int64,y:int64=2):int64{return Helper(x)+y;}
export c const kirTestPositive=(x:int64):boolean=>x>0;
export c function kirTestNot(x:boolean):boolean{return !x;}
export c function kirTestTouch(x:uint8):void{let local=x;local+=1;}
export c function kirTestNarrow(x:uint8):uint8{return x+1;}
export function NativeOnly(x:int64):int64{return kirTestAdd(x);}`

const cabiLibraryReference = `#include "library.h"

// Signed overflow is undefined; the differential inputs keep x + 1 + y in range.
int64_t kirTestAdd(int64_t x, int64_t y) noexcept { return x + 1 + y; }
bool kirTestPositive(int64_t x) noexcept { return x > 0; }
bool kirTestNot(bool x) noexcept { return !x; }
void kirTestTouch(uint8_t x) noexcept { static_cast<void>(static_cast<uint8_t>(x + 1)); }
uint8_t kirTestNarrow(uint8_t x) noexcept { return static_cast<uint8_t>(x + 1); }
`

func TestCPPFrontendCABILibraryDifferential(t *testing.T) {
	data, d, e := invokeLibrary(t, buildFrontend(t), cabiLibrarySource)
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
	header, e := kir.EmitCABIHeader(m)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(header), "NativeOnly") || strings.Contains(string(header), "Helper") || strings.Contains(string(header), "source_fn_") {
		t.Fatal("unselected symbol exposed")
	}
	dir := t.TempDir()
	cpp := filepath.Join(dir, "library.cpp")
	reference := filepath.Join(dir, "reference.cpp")
	client := filepath.Join(dir, "client.c")
	cClient := `#include "library.h"
#include <stdio.h>
#include <inttypes.h>
int main(void){int64_t x=0;while(scanf("%" SCNd64,&x)==1){kirTestTouch(255);printf("%" PRId64 " %u %u %u\n",kirTestAdd(x,2),(unsigned)kirTestPositive(x),(unsigned)kirTestNot(255),(unsigned)kirTestNarrow(255));}return 0;}`
	for path, data := range map[string][]byte{
		cpp:                             append([]byte(koichirogate.ImplementationOptIns), artifact.Source...),
		reference:                       []byte(koichirogate.ImplementationOptIns + cabiLibraryReference),
		filepath.Join(dir, "library.h"): header,
		client:                          []byte(koichirogate.ImplementationOptIns + cClient),
	} {
		if e := os.WriteFile(path, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	checkNativeOwnerKoichiro(t, cpp, reference)
	checkNativeOwnerKoichiroFlags(t, []string{"-std=c11"}, client)
	var input strings.Builder
	// kirTestAdd(x, 2) computes x + 3 with signed int64 arithmetic, so the
	// largest defined input is INT64_MAX - 3.
	values := []int64{-9223372036854775808, -9223372036854775807, 9223372036854775803, 9223372036854775804}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		object := filepath.Join(dir, "client.o")
		if out, e := exec.Command("clang", "-std=c11", "-Wall", "-Wextra", "-Werror", opt, "-c", client, "-o", object).CombinedOutput(); e != nil {
			t.Fatalf("C header: %v %s", e, out)
		}
		runClient := func(source string) string {
			t.Helper()
			binary := filepath.Join(dir, "client")
			if out, e := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie", source, object, "-o", binary).CombinedOutput(); e != nil {
				t.Fatalf("link %s: %v %s", source, e, out)
			}
			cmd := exec.Command(binary)
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0")
			cmd.Stdin = strings.NewReader(input.String())
			out, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatalf("run %s: %v %s", source, e, out)
			}
			return string(out)
		}
		want, got := runClient(reference), runClient(cpp)
		if got != want {
			t.Fatalf("C ABI mismatch at %s\ngot:\n%s\nwant:\n%s", opt, got, want)
		}
	}
	t.Log("205 inputs match handwritten C++ via separately compiled C11 client at O0/O2 with ASan/UBSan")
}

func TestCPPFrontendCABILibraryRejections(t *testing.T) {
	for _, source := range []string{
		`export c function main():void{}`,
		`export c function kir_reserved():void{}`,
		`export c function source_fn_0():void{}`,
		`export c function Bad(x:[1]int64):void{}`,
		`export c function Bad():()=>int64{return null;}`,
		`export c function Bad(x:{v:string}):void{}`,
		`export c function Bad(x:{}):void{}`,
		`export c function Bad(x:{v:[1]int64}):void{}`,
		`export c function Bad(x:{restrict:uint8}):void{}`,
		`class LocalRecord{value:int64;} export c function Bad(x:LocalRecord):void{}`,
		// C ABI aggregates are nominal structs in declaration order.
		`export c function Bad(x:{value:uint8}):void{}`,
		`type Pair = {second:uint8; first:uint8}; export c function Bad():Pair{const p:Pair={first:1,second:2}; return p;}`,
		`type Aligned = struct alignas(16) {value:uint8}; export c function Bad(x:Aligned):void{}`,
		`type Packet = struct {value:uint8}; export function Bad(x:Packet):void{}`,
	} {
		out, d, e := invokeLibrary(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted invalid C export: %s", source)
		}
	}
	if out, _, e := invoke(t, buildFrontend(t), `export c function result():int64{return 1;}`); e == nil || len(out) != 0 {
		t.Fatal("C export outside library accepted")
	}
}
