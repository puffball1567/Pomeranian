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

func TestCPPFrontendBoundedBoxesModules(t *testing.T) {
	capacity := uint32(2)
	dir := writeSourceModules(t, map[string]string{"box.kirsrc": boundedBoxSource + `export function Run(n:int64):int64{return Evaluate(n);}`, "main.kirsrc": `import {Run as calculate} from "./box.kirsrc";function result():int64{return calculate(7);}`})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", BoxSlots: &capacity}, nil)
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
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", handwrittenBoundedBox(7, 2)), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendBoundedBoxesLibrary(t *testing.T) {
	capacity := uint32(3)
	source := boundedBoxSource + `export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "sample", BoxSlots: &capacity})
	if err != nil {
		t.Fatal(err)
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
	if strings.Contains(string(artifact.Header), "bounded_box") || strings.Contains(string(cabi), "bounded_box") {
		t.Fatal("private pool escaped into public ABI")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<sample::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, n)
		v := handwrittenBoundedBox(n, 3)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	for _, api := range []string{`export function expose(p:Owner):int64{return score(p);}`, `export function expose():Owner{return tryBox(1);}`, `export c function expose(p:Owner):int64{return score(p);}`} {
		out, err := generateCPPImport(t, boundedBoxSource+api, sourcecompiler.Options{Emit: "cpp", Library: "sample", BoxSlots: &capacity})
		if err == nil || len(out) != 0 {
			t.Fatal("public bounded owner accepted")
		}
	}
}

func TestCPPFrontendBoundedBoxesNoHeap(t *testing.T) {
	m := boundedSourceModule(t, boundedBoxSource, 3)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	dir := t.TempDir()
	path := filepath.Join(dir, "pool.cpp")
	object := filepath.Join(dir, "pool.o")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang++", "-std=c++20", "-O0", "-c", path, "-o", object).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}
	out, err := exec.Command("nm", "-u", object).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"malloc", "calloc", "realloc", "free", "_Zn", "_Zd", "__atomic_", "pthread_mutex"} {
		if strings.Contains(string(out), symbol) {
			t.Fatalf("bounded scalar workload imports allocation or lock fallback %q: %s", symbol, out)
		}
	}
}
