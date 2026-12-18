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

func TestCPPFrontendDynamicArraysLibrary(t *testing.T) {
	source := dynamicArraySource + `
export function Total(seed:uint32,i:int64,n:uint32):uint64{return Values(seed,i,n);}
export c function totalC(seed:uint32,i:int64,n:uint32):uint64{return Values(seed,i,n);}`
	data, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private dynamic storage leaked into public ABI")
	}
	dir := t.TempDir()
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t i;while(std::cin>>s>>i>>n){std::cout<<sample::Total(s,i,n)<<' '<<totalC(s,i,n)<<'\n';}}`
	for name, value := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(client), "cabi.h": cabi} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	cases := dynamicArrayInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.seed, c.index, c.n)
		v := strings.Fields(dynamicArrayExpected(c))[0]
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs x two scalar public results per executed native mode; dynamic storage remains private", len(cases))
}

func TestCPPFrontendDynamicArraysLibraryRejections(t *testing.T) {
	frontend := buildFrontend(t)
	sources := []string{
		`export function Bad(xs:Array<int64>):int64{return len(xs);}`,
		`export function Bad():Array<int64>{return [1];}`,
		`export c function bad(xs:Array<int64>):int64{return len(xs);}`,
		`export c function bad():Array<int64>{return [1];}`,
		`export function Bad(xs:{a:Array<int64>}):int64{return len(xs.a);}`,
		`export function Bad(xs:[1]Array<int64>):int64{return len(xs[0]);}`,
		`export function Bad(f:(xs:Array<int64>)=>int64):int64{return 0;}`,
	}
	for i, source := range sources {
		out, diag, err := invokeLibrary(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("public dynamic ABI case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
	t.Logf("%d public dynamic signatures rejected normally, including nested aggregates and callbacks", len(sources))
}
