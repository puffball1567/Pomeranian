package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendScalarReferencesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"refs.kirsrc": `export function read(r:Ref<int64>):int64{const n=refRead(r);if(n.ok){return n.value;}return -1;}export function equal(a:Ref<int64>,b:Ref<int64>):boolean{return refEqual(a,b);}`,
		"main.kirsrc": `import {read as lookup,equal} from "./refs.kirsrc";function result():int64{let p:Box<int64>=box(7);let score=lookup(null);{const r=boxRef(p);const s=r;score+=lookup(r)+(equal(r,s)?11:0);}boxWrite(p,19);return score+lookup(boxRef(p));}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	value := int64(7)
	p := &value
	score := int64(-1)
	{
		r, s := p, p
		score += *r
		if r == s {
			score += 11
		}
	}
	*p = 19
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", score+*p), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendScalarReferencesLibrary(t *testing.T) {
	source := scalarReferenceSource + `export function Run(seed:int64):int64{return Evaluate(seed);}export c function runC(seed:int64):int64{return Evaluate(seed);}`
	out, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatalf("frontend: %v %s", err, diagnostic)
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
	if strings.Contains(string(artifact.Header), "kir_scalar_ref") || strings.Contains(string(cabi), "kir_scalar_ref") {
		t.Fatal("private reference type leaked into public ABI")
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){std::cout<<sample::Run(seed)<<' '<<runC(seed)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	for _, seed := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, seed)
		n := handwrittenScalarReference(seed)
		fmt.Fprintln(&want, n, n)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendScalarReferencesLibraryRejections(t *testing.T) {
	for _, source := range []string{
		`export function Bad(r:Ref<int64>):int64{return refRead(r).value;}`,
		`export c function bad(r:Ref<int64>):int64{return refRead(r).value;}`,
		`export function Bad(p:Box<int64>):Ref<int64>{return boxRef(p);}`,
	} {
		out, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
		exit, ok := err.(*exec.ExitError)
		want := "public library"
		if strings.HasPrefix(source, "export c ") {
			want = "C ABI export parameter"
		}
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, want) {
			t.Fatalf("public/native reference transport accepted or crashed: %v %s", err, diagnostic)
		}
	}
}
