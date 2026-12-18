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

func testDynamicAlgorithmsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function decorate(xs:Array<string>):Array<string>{const suffix="\0🐱long-owned-012345678901234567890";return map(xs,(s:string):string=>s+suffix);}export function size(xs:Array<string>):int64{return reduce(xs,(n:int64,s:string):int64=>n+len(s),0);}`,
		"main.kirsrc":  `import {decorate,size} from "./words.kirsrc";function result():int64{const original:Array<string> = ["one","two",""];const copied=decorate(original);return size(copied)*100+size(original);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	original := []string{"one", "two", ""}
	copied := make([]string, len(original))
	var before, after int64
	for i, s := range original {
		copied[i] = s + "\x00🐱long-owned-012345678901234567890"
		before += int64(len(s))
		after += int64(len(copied[i]))
	}
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", after*100+before), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicAlgorithmLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 const initial:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(initial,0,int64(n));
 const bias=seed;const mapped=map(xs,(v:uint64,i:int64):uint64=>v+bias+uint64(i));
 const left=reduce(mapped,(a:uint64,v:uint64):uint64=>a*uint64(7)+v,seed);
 const right=reduceRight(mapped,(a:uint64,v:uint64):uint64=>a*uint64(7)+v,seed);
 const matched=countIf(xs,(v:uint64):boolean=>v==bias);
 return int64(left+right)+matched;
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func testDynamicAlgorithmsLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicAlgorithmLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "algorithms")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private vector leaked through ABI")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<algorithms::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	seen := map[[2]uint64]bool{}
	for _, row := range genericLoopInputs() {
		key := [2]uint64{row.seed, uint64(row.n)}
		if seen[key] {
			continue
		}
		seen[key] = true
		fmt.Fprintln(&input, row.seed, row.n)
		values := []uint64{row.seed, 0, row.seed, ^uint64(0), 1}
		values = values[:int(row.n)]
		mapped := make([]uint64, len(values))
		count := int64(0)
		left, right := row.seed, row.seed
		for i, v := range values {
			mapped[i] = v + row.seed + uint64(i)
			if v == row.seed {
				count++
			}
			left = left*7 + mapped[i]
		}
		for i := len(mapped) - 1; i >= 0; i-- {
			right = right*7 + mapped[i]
		}
		score := int64(left+right) + count
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d distinct seed/length inputs × 2 scalar APIs", len(seen))
}
