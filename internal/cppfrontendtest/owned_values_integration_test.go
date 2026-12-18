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

func TestCPPFrontendOwnedValuesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"owner.kirsrc": `type Owner=Box<int64>;export function create(n:int64):Owner{return box(n);}export function read(p:Owner):int64{return boxRead(p);}export function transfer(p:Owner):Owner{return p;}`,
		"main.kirsrc":  `import {create as make,read,transfer} from "./owner.kirsrc";function result():int64{const x=make(19);const before=read(x);const y=transfer(x);return before+read(y);}`,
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
	value := int64(19)
	owner := &value
	want := *owner + *owner
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendOwnedValuesLibrary(t *testing.T) {
	source := ownedValuesSource + `export function Run(seed:int64):int64{return Evaluate(seed);}export c function runC(seed:int64):int64{return Evaluate(seed);}`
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
		t.Fatal("private owners leaked into public headers")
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
		value := handwrittenOwnedEvaluation(seed)
		fmt.Fprintln(&want, value, value)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendOwnedValuesLibraryRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`export function Bad(x:Box<int64>):int64{return boxRead(x);}`,
		`export function Bad():Box<int64>{return box(1);}`,
		`export c function bad(x:Box<int64>):int64{return boxRead(x);}`,
		`export c function bad():Box<int64>{return box(1);}`,
	} {
		out, diagnostic, err := invokeLibrary(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
			t.Fatalf("public owner signature accepted or crashed: %v %s", err, diagnostic)
		}
	}
}
