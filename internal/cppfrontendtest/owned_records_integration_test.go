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

func TestCPPFrontendOwnedRecordsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"owner.kirsrc": `type R={p:Box<int64>,n:int64};export function make(n:int64):R{return {p:box(n+1),n:n};}export function read(r:R):int64{return boxRead(r.p)+r.n;}export function pass(r:R):R{return r;}`,
		"main.kirsrc":  `import {make as create,read,pass} from "./owner.kirsrc";function result():int64{const a=create(19);const before=read(a);const b=pass(a);return before+read(b);}`,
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
	value, number := int64(20), int64(19)
	owner := &value
	want := (*owner + number) * 2
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendOwnedRecordsLibrary(t *testing.T) {
	source := ownedRecordSource + `export function Run(seed:int64):int64{return Evaluate(seed);}export c function runC(seed:int64):int64{return Evaluate(seed);}`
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
		t.Fatal("private owner records leaked into public headers")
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
		value := handwrittenOwnedRecordEvaluation(seed)
		fmt.Fprintln(&want, value, value)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendOwnedRecordsLibraryRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`export function Bad(r:{p:Box<int64>}):int64{return boxRead(r.p);}`,
		`export function Bad():{p:Box<int64>}{return {p:box(1)};}`,
		`export c function bad(r:{p:Box<int64>}):int64{return boxRead(r.p);}`,
		`export c function bad():{p:Box<int64>}{return {p:box(1)};}`,
	} {
		out, diagnostic, err := invokeLibrary(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
			t.Fatalf("public owner record accepted or crashed: %v %s", err, diagnostic)
		}
	}
}
