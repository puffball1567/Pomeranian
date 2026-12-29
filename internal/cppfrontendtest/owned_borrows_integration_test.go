package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedBorrowsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"owner.kirsrc": `export function put(p:Box<int64>,n:int64):void{boxWrite(p,n);}export function read(p:Box<int64>):int64{return boxRead(p);}export function change(p:Box<int64>):void{const next=read(p)+3;put(p,next);}`,
		"main.kirsrc":  `import {put as store,read,change} from "./owner.kirsrc";function result():int64{let p:Box<int64>=box(7);change(p);const before=read(p);store(p,19);return before+read(p);}`,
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
	*p += 3
	before := *p
	*p = 19
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", before+*p), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendOwnedBorrowsLibrary(t *testing.T) {
	source := ownedBorrowSource + `export function Run(seed:int64):int64{return Evaluate(seed);}export c function runC(seed:int64):int64{return Evaluate(seed);}`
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
	if strings.Contains(string(artifact.Header), "kir_owned_scalar") || strings.Contains(string(cabi), "kir_owned_scalar") {
		t.Fatal("private borrow leaked into public ABI")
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
		v := handwrittenOwnedBorrow(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendOwnedBorrowsEvaluationOrder(t *testing.T) {
	catalog := traceFixtureCatalog(t)
	source := `import cpp {Mark,Trace,Calls} from "variadic_order";
function set(p:Box<int64>,n:int64):void{boxWrite(p,n);}
function result():int64{let p=box(Mark(1));boxWrite(p,Mark(boxRead(p)+1));const next=Mark(boxRead(p)+1);set(p,next);boxWrite(p,Mark(4)+Mark(5));const n=boxRead(p);const trace=Trace();const calls=Calls();return n+trace*100+calls;}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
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
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	var trace, calls int64
	mark := func(n int64) int64 { trace = trace*10 + n; calls++; return n }
	value := mark(1)
	p := &value
	*p = mark(*p + 1)
	*p = mark(*p + 1)
	*p = mark(4) + mark(5)
	want := *p + trace*100 + calls
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
