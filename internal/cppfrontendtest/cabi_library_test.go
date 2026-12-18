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
	client := filepath.Join(dir, "client.c")
	for path, data := range map[string][]byte{cpp: artifact.Source, filepath.Join(dir, "library.h"): header, client: []byte(`#include "library.h"
#include <stdio.h>
#include <inttypes.h>
int main(void){int64_t x;while(scanf("%" SCNd64,&x)==1){kirTestTouch(255);printf("%" PRId64 " %u %u %u\n",kirTestAdd(x,2),(unsigned)kirTestPositive(x),(unsigned)kirTestNot(255),(unsigned)kirTestNarrow(255));}return 0;}`)} {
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
		fmt.Fprintln(&input, x)
		positive := 0
		if x > 0 {
			positive = 1
		}
		fmt.Fprintf(&want, "%d %d 0 0\n", (x+1)+2, positive)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		object := filepath.Join(dir, "client.o")
		binary := filepath.Join(dir, "client")
		if out, e := exec.Command("clang", "-std=c11", "-Wall", "-Wextra", "-Werror", opt, "-c", client, "-o", object).CombinedOutput(); e != nil {
			t.Fatalf("C header: %v %s", e, out)
		}
		if out, e := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie", cpp, object, "-o", binary).CombinedOutput(); e != nil {
			t.Fatalf("link: %v %s", e, out)
		}
		cmd := exec.Command(binary)
		cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0")
		cmd.Stdin = strings.NewReader(input.String())
		out, e := cmd.CombinedOutput()
		if e != nil || string(out) != want.String() {
			t.Fatalf("C ABI mismatch: %v %s", e, out)
		}
	}
	t.Log("203 inputs match handwritten Go via separately compiled C11 client at O0/O2 with ASan/UBSan")
}

func TestCPPFrontendCABILibraryRejections(t *testing.T) {
	for _, source := range []string{`export c function main():void{}`, `export c function kir_reserved():void{}`, `export c function source_fn_0():void{}`, `export c function Bad(x:[1]int64):void{}`, `export c function Bad():()=>int64{return null;}`, `export c function Bad(x:boolean):{v:boolean}{return {v:x};}`} {
		out, d, e := invokeLibrary(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted invalid C export: %s", source)
		}
	}
	if out, _, e := invoke(t, buildFrontend(t), `export c function result():int64{return 1;}`); e == nil || len(out) != 0 {
		t.Fatal("C export outside library accepted")
	}
}
