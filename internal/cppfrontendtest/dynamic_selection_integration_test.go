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

func testDynamicSelectionModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function keep(xs:Array<string>,needle:string):Array<string>{const target=needle;return filter(xs,(s:string):boolean=>s==target);}export function first(xs:Array<string>):{ok:boolean,value:string}{return find(xs,(s:string):boolean=>true);}export function last(xs:Array<string>,fallback:string):string{return findLastOr(xs,(s:string):boolean=>len(s)>0,fallback);}`,
		"main.kirsrc":  `import {keep,first,last} from "./words.kirsrc";function result():int64{const original:Array<string> = ["","long-owned-012345678901234567890","tail"];const chosen=keep(original,"long-owned-012345678901234567890");let found=first(chosen);found.value+="!";return chosen.length*10000+len(found.value)*100+len(last(original,"fallback"))*10+len(arrayRead(chosen,0).value)+original.length;}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	original := []string{"", "long-owned-012345678901234567890", "tail"}
	var chosen []string
	for _, s := range original {
		if s == original[1] {
			chosen = append(chosen, s)
		}
	}
	found := chosen[0] + "!"
	last := "fallback"
	for i := len(original) - 1; i >= 0; i-- {
		if len(original[i]) > 0 {
			last = original[i]
			break
		}
	}
	want := len(chosen)*10000 + len(found)*100 + len(last)*10 + len(chosen[0]) + len(original)
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicSelectionLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 const original:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(original,0,int64(n));const bias=seed;
 const kept=filter(xs,(v:uint64,i:int64):boolean=>v==bias||i%2==1);
 const first=find(kept,(v:uint64):boolean=>v==bias);const last=findLast(kept,(v:uint64):boolean=>v==bias);
 const low=findOr(xs,(v:uint64):boolean=>v==uint64(0),17);const high=findLastOr(xs,(v:uint64):boolean=>v==uint64(0),19);
 let sum=uint64(3);for(const value of kept){sum=sum*uint64(7)+value;}
 return int64(sum+first.value+last.value+low+high)+(first.ok?1:0)+(last.ok?2:0);
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func testDynamicSelectionLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicSelectionLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "selection")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private selection storage leaked through ABI")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<selection::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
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
		var kept []uint64
		for i, v := range values {
			if v == row.seed || i%2 == 1 {
				kept = append(kept, v)
			}
		}
		var first, last uint64
		var flags int64
		for _, v := range kept {
			if v == row.seed {
				first = v
				flags++
				break
			}
		}
		for i := len(kept) - 1; i >= 0; i-- {
			if kept[i] == row.seed {
				last = kept[i]
				flags += 2
				break
			}
		}
		low, high := uint64(17), uint64(19)
		for _, v := range values {
			if v == 0 {
				low = v
				break
			}
		}
		for i := len(values) - 1; i >= 0; i-- {
			if values[i] == 0 {
				high = values[i]
				break
			}
		}
		sum := uint64(3)
		for _, v := range kept {
			sum = sum*7 + v
		}
		score := int64(sum+first+last+low+high) + flags
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d distinct seed/length inputs × two scalar APIs", len(seen))
}
