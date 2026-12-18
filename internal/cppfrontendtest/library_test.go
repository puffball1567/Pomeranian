package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const librarySource = `function Helper(x:int64):int64{return x+1;}
export function Add(x:int64,y:int64=2):int64{return Helper(x)+y;}
export const Positive=(x:int64):boolean=>x>0;
export function Touch(x:uint8):void{let local=x;local+=1;}
export function Narrow(x:uint8):uint8{return x+1;}`

func invokeLibrary(t *testing.T, binary, source string) ([]byte, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "--library")
	cmd.Stdin = strings.NewReader(source)
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	return out.Bytes(), diagnostic.String(), err
}

func TestCPPFrontendLibraryDifferential(t *testing.T) {
	frontend := buildFrontend(t)
	data, d, e := invokeLibrary(t, frontend, librarySource)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	m, e := kir.Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	if !m.Library || m.Entry != "" || len(m.Exports) != 4 {
		t.Fatal("incorrect library metadata")
	}
	artifact, e := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(artifact.Header), "Helper") || strings.Contains(string(artifact.Header), "extern \"C\"") {
		t.Fatal("private helper or C ABI leaked into header")
	}
	dir := t.TempDir()
	cpp := filepath.Join(dir, "library.cpp")
	header := filepath.Join(dir, "library.hpp")
	client := filepath.Join(dir, "client.cpp")
	for path, data := range map[string][]byte{cpp: artifact.Source, header: artifact.Header, client: []byte(`#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x){sample::Touch(255);std::cout<<sample::Add(x,2)<<" "<<sample::Positive(x)<<" "<<unsigned(sample::Narrow(255))<<'\n';}}`)} {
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
		fmt.Fprintf(&want, "%d %d 0\n", (x+1)+2, positive)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "client"+opt)
		cmd := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all", cpp, client, "-o", binary)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("build: %v %s", e, out)
		}
		cmd = exec.Command(binary)
		cmd.Stdin = strings.NewReader(input.String())
		out, e := cmd.CombinedOutput()
		if e != nil || string(out) != want.String() {
			t.Fatalf("library mismatch %s: %v %s", opt, e, out)
		}
	}
	t.Log("203 inputs match handwritten Go; separate C++ client/header linkage at O0/O2 with UBSan")
}

func TestCPPFrontendLibraryRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{`function Helper():int64{return 1;}`, `export c function Bad(x:[1]{v:int64}):int64{return 0;}`, `export c function Bad():{x:int64}{return {x:1};}`, `export function _Bad():void{}`, `export function class():void{}`, `export function add():void{}export function Add():void{}`, `export c function Bad(x:()=>int64):void{}`, `export function Bad():int64{}`} {
		out, d, e := invokeLibrary(t, frontend, source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid library accepted: %s", source)
		}
	}
	if out, d, e := invoke(t, frontend, `export function result():int64{return 1;}`); e == nil || len(out) != 0 || d == "" {
		t.Fatal("executable export accepted")
	}
	cmd := exec.Command(frontend, "--unknown")
	if out, e := cmd.CombinedOutput(); e == nil || !strings.Contains(string(out), "usage:") {
		t.Fatal("unknown mode accepted")
	}
}

func checkLibraryMemory(t *testing.T, binary string) {
	t.Helper()
	out, d, e := invokeLibrary(t, binary, memoryLibrarySource)
	if e != nil || strings.Contains(d, "ERROR:") || strings.Contains(d, "runtime error:") || strings.Contains(d, "FATAL") || len(out) == 0 {
		t.Fatalf("library memory check: %v %s", e, d)
	}
}
