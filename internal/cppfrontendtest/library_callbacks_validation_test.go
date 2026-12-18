package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendLibraryCallbacksRejections(t *testing.T) {
	for _, source := range []string{
		`export c function Bad(f:()=>void):void{}`,
		`export c function Bad():()=>void{return null;}`,
		`export function Bad(f:(r:{x:int64})=>void):void{}`,
		`export function Bad(f:()=>{x:int64}):void{}`,
		`export function Bad(f:[0]()=>[0]{x:int64}):void{}`,
		`export function Bad(f:()=>()=>{x:int64}):void{}`,
		`export function Bad():()=>{x:int64}{return null;}`,
		`export function Bad(x:int64):(v:int64)=>int64{return (v:int64):int64=>x+v;}`,
	} {
		out, d, err := invokeLibrary(t, buildFrontend(t), source)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid callback API accepted: %s", source)
		}
	}
}

func TestCPPFrontendLibraryCallbacksNativeContract(t *testing.T) {
	a := callbackLibraryArtifact(t)
	dir := t.TempDir()
	header := filepath.Join(dir, "library.hpp")
	if err := os.WriteFile(header, a.Header, 0600); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{
		`std::int64_t F(std::int64_t x){return x;} void Check(){sample::Apply(1,F);}`,
		`bool F(std::int64_t) noexcept{return true;} void Check(){sample::Apply(1,F);}`,
		`void Check(){std::int64_t x=1;sample::Apply(1,[x](std::int64_t y) noexcept{return x+y;});}`,
	} {
		cmd := exec.Command("clang++", "-std=c++20", "-fsyntax-only", "-x", "c++", "-I", dir, "-")
		cmd.Stdin = strings.NewReader("#include \"library.hpp\"\n" + code)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "error:") {
			t.Fatalf("incompatible native callback accepted: %v %s", err, out)
		}
	}
	// A null callback may be stored or forwarded, but direct invocation must trap.
	observed, err := nativefailstoptest.ObserveCPP(a.Source)
	if err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		library := filepath.Join(dir, "library.cpp")
		if err := os.WriteFile(library, observed, 0600); err != nil {
			t.Fatal(err)
		}
		binary := filepath.Join(dir, "trap")
		cmd := exec.Command("clang++", "-std=c++20", opt, "-I", dir, library, "-x", "c++", "-", "-o", binary)
		cmd.Stdin = strings.NewReader("#include \"library.hpp\"\nint main(){return static_cast<int>(sample::Arrow(1,nullptr));}")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("compile trap: %v %s", err, out)
		}
		out, err := exec.Command(binary).CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("expected null-call trap: %v %s", err, out)
		}
		if !nativefailstoptest.Stopped(exit) {
			t.Fatalf("expected explicit trap, not an arbitrary failure: %v %s", err, out)
		}
	}
}

func TestCPPFrontendLibraryCallbacksCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{
		{callbackLibrarySource, false},
		{`export function Bad(f:()=>{x:int64}):void{}`, true},
		{`export c function Bad(f:()=>void):void{}`, true},
	}, true)
}
