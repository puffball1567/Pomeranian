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

func TestCPPFrontendMapsLibrary(t *testing.T) {
	source := mapSource + `export function Total(seed:uint32,k:int64,n:uint32):uint64{return Values(seed,k,n);}export c function totalC(seed:uint32,k:int64,n:uint32):uint64{return Values(seed,k,n);}`
	out, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(out)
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
	if strings.Contains(string(artifact.Header), "unordered_map") || strings.Contains(string(cabi), "unordered_map") {
		t.Fatal("private Map leaked into public ABI")
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t k;while(std::cin>>s>>k>>n){std::cout<<sample::Total(s,k,n)<<' '<<totalC(s,k,n)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	cases := mapInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.seed, c.key, c.n)
		v := strings.Fields(mapExpected(c))[0]
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs x two scalar public results per executed native mode; Maps remain private", len(cases))
}
func TestCPPFrontendMapsLibraryRejections(t *testing.T) {
	frontend := buildFrontend(t)
	sources := []string{
		`export function Bad(m:Map<int64,int64>):int64{return len(m);}`,
		`export function Bad():Map<int64,int64>{return new Map<int64,int64>();}`,
		`export c function bad(m:Map<int64,int64>):int64{return len(m);}`,
		`export c function bad():Map<int64,int64>{return new Map<int64,int64>();}`,
		`export function Bad(m:{m:Map<int64,int64>}):int64{return len(m.m);}`,
		`export function Bad(m:[1]Map<int64,int64>):int64{return len(m[0]);}`,
		`export function Bad(f:(m:Map<int64,int64>)=>int64):int64{return 0;}`,
	}
	for i, source := range sources {
		out, diag, err := invokeLibrary(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("public Map case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
	t.Logf("%d direct/nested public Map signatures rejected normally", len(sources))
}
