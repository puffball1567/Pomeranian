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

func TestCPPFrontendDynamicIterationModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"items.kirsrc": `export function make():Array<string>{return ["one","two"];}export function join(values:Array<string>):Array<string>{return concat(values,["three"]);}`,
		"main.kirsrc":  `import {make,join} from "./items.kirsrc";function result():int64{let values=join(make());let sum=0;for(const [i,value] of values.entries()){values=[];sum+=i+len(value);}return sum+values.length;}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	values := []string{"one", "two"}
	values = append(append([]string(nil), values...), "three")
	var sum int64
	for i, value := range append([]string(nil), values...) {
		values = nil
		sum += int64(i + len(value))
	}
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", sum+int64(len(values))), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicIterationLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 const value=int64(seed);let values:Array<int64> = slice([value,int64(0),value,int64(-1),int64(1)],0,int64(n));let sum:int64=0;
 for(let [index,item] of concat(values,values).entries()){values=append(values,9);index+=2;if(index%3==0){continue;}sum+=item*index;}
 return sum+values.length*17;
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func handwrittenIterationScore(row collectionInput) int64 {
	value := int64(row.seed)
	values := []int64{value, 0, value, -1, 1}
	values = append([]int64(nil), values[:int(row.n)]...)
	joined := append(append([]int64(nil), values...), values...)
	var sum int64
	for i, item := range joined {
		values = append(append([]int64(nil), values...), 9)
		index := int64(i) + 2
		if index%3 == 0 {
			continue
		}
		sum += item * index
	}
	return sum + int64(len(values))*17
}

func TestCPPFrontendDynamicIterationLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicIterationLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "iteration")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private array leaked through public headers")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<iteration::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
	dir := t.TempDir()
	for name, bytes := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), bytes, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range collectionInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		score := handwrittenIterationScore(row)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
