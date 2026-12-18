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

func TestCPPFrontendSharedBoxesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"shared.kirsrc": `export function create(n:int64):SharedBox<int64>{return sharedBox(n);}export function observe(p:SharedBox<int64>):WeakBox<int64>{return weakBox(p);}`,
		"main.kirsrc":   `import {create,observe} from "./shared.kirsrc";function result():int64{let p=create(42);const w=observe(p);const alias=p;p=null;return weakRead(w).value+sharedRead(alias).value;}`,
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
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "84\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendSharedBoxesLibrary(t *testing.T) {
	source := sharedBoxSource + `export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "sample"})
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
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "shared_ptr") || strings.Contains(string(header), "weak_ptr") {
			t.Fatal("private shared representation escaped API")
		}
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
	for _, seed := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenSharedBox(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
