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

func testDynamicFlatMapModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function expand(xs:Array<string>):Array<string>{const suffix="owned-suffix-012345678901234567890";return flatMap(xs,(s:string):Array<string> => {if(len(s)==0){return [];}return [s,s+suffix];});}`,
		"main.kirsrc":  `import {expand} from "./words.kirsrc";function result():int64{const original:Array<string> = ["","long-owned-012345678901234567890","tail"];const expanded=expand(original);let changed=arrayRead(expanded,0).value;changed+="!";let hash=0;for(const s of expanded){hash=hash*7+len(s);}return hash+len(changed)+len(arrayRead(original,1).value)+len(arrayRead(expanded,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	original := []string{"", "long-owned-012345678901234567890", "tail"}
	var expanded []string
	for _, s := range original {
		if s != "" {
			expanded = append(expanded, s, s+"owned-suffix-012345678901234567890")
		}
	}
	hash := 0
	for _, s := range expanded {
		hash = hash*7 + len(s)
	}
	want := hash + len(expanded[0]+"!") + len(original[1]) + len(expanded[0])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicFlatMapLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 const base:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(base,0,int64(n));const bias=seed;
 const dynamic=flatMap(xs,(v:uint64,i:int64):Array<uint64> => {if(i%2==0){return [];}return [v,v+bias];});
 const fixed=flatMap(xs,(v:uint64):[2]uint64=>[v,v]);
 let sum=uint64(3);for(const v of dynamic){sum=sum*uint64(7)+v;}for(const v of fixed){sum=sum*uint64(7)+v;}
 return int64(sum);
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func testDynamicFlatMapLibrary(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicFlatMapLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "flatmap_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private flatMap storage escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<flatmap_api::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := dynamicSortInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n)
		values := []uint64{row.seed, 0, row.seed, ^uint64(0), 1}
		values = values[:row.n]
		sum := uint64(3)
		for i, v := range values {
			if i%2 != 0 {
				sum = sum*7 + v
				sum = sum*7 + v + row.seed
			}
		}
		for _, v := range values {
			sum = sum*7 + v
			sum = sum*7 + v
		}
		score := int64(sum)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d distinct seed/length pairs × two scalar public APIs", len(rows))
}
