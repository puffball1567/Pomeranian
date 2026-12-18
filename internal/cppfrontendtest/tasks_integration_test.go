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

func TestCPPFrontendTasksModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"workers.kirsrc": `function Hidden(n:int64):int64{return n*3;}export function Work(n:int64):int64{return Hidden(n)+1;}export function Start(n:int64):Task<int64>{return startTask(Work,n);}`,
		"main.kirsrc":    `import {Start,Work} from "./workers.kirsrc";function result():int64{const a=Start(5);const b=startTask(Work,7);return taskJoin(a).value+taskJoin(b).value;}`,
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
	checkMapNativeModes(t, cpp, "", "38\n", []string{"O0", "O2", "gcc", "asan", "valgrind", "tsan"}, "-pthread")
}

func TestCPPFrontendTasksLibrary(t *testing.T) {
	source := taskSource + `export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "shared_future") || strings.Contains(string(header), "future") {
		t.Fatal("private task representation escaped native API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<sample::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), a.Source...), "library.hpp": a.Header, "cabi.h": header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenTasks(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-pthread")
}
