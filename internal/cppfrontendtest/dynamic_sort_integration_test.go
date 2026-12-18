package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func testDynamicSortModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function ordered(xs:Array<string>):Array<string>{const suffix="owned-key-012345678901234567890";return toSortedBy(xs,(s:string):string=>s+suffix);}export function byLength(xs:Array<string>):Array<string>{return toSorted(xs,(a:string,b:string):int64=>len(a)<len(b)?-1:(len(a)>len(b)?1:0));}`,
		"main.kirsrc":  `import {ordered,byLength} from "./words.kirsrc";function result():int64{const original:Array<string> = ["bb","a","cc",""];const sorted=byLength(original);const lexical=ordered(original);let changed=arrayRead(sorted,1).value;changed+="changed-owned-012345678901234567890";let hash=0;for(const v of sorted){hash=hash*7+len(v);}for(const v of lexical){hash=hash*7+len(v);}return hash+len(changed)+len(arrayRead(original,0).value)+len(arrayRead(sorted,1).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	original := []string{"bb", "a", "cc", ""}
	byLength := append([]string(nil), original...)
	lexical := append([]string(nil), original...)
	sort.SliceStable(byLength, func(i, j int) bool { return len(byLength[i]) < len(byLength[j]) })
	sort.SliceStable(lexical, func(i, j int) bool {
		return lexical[i]+"owned-key-012345678901234567890" < lexical[j]+"owned-key-012345678901234567890"
	})
	hash := 0
	for _, v := range byLength {
		hash = hash*7 + len(v)
	}
	for _, v := range lexical {
		hash = hash*7 + len(v)
	}
	want := hash + len(byLength[1]+"changed-owned-012345678901234567890") + len(original[0]) + len(byLength[1])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicSortLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 const base:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(base,0,int64(n));
 const a=toSorted(xs,(a:uint64,b:uint64):int8=>a<b?-1:(a>b?1:0));
 const bias=seed;const b=toSortedBy(xs,(v:uint64,i:int64):uint8=>uint8(bias+uint64(i)*uint64(17)));
 let sum=uint64(3);for(const v of a){sum=sum*uint64(7)+v;}for(const v of b){sum=sum*uint64(7)+v;}
 return int64(sum);
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func testDynamicSortLibrary(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicSortLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sort_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private sort storage escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<sort_api::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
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
		base := []uint64{row.seed, 0, row.seed, ^uint64(0), 1}
		base = base[:row.n]
		a := append([]uint64(nil), base...)
		sort.SliceStable(a, func(i, j int) bool { return a[i] < a[j] })
		indices := make([]int, len(base))
		for i := range indices {
			indices[i] = i
		}
		sort.SliceStable(indices, func(i, j int) bool {
			return uint8(row.seed+uint64(indices[i])*17) < uint8(row.seed+uint64(indices[j])*17)
		})
		sum := uint64(3)
		for _, v := range a {
			sum = sum*7 + v
		}
		for _, i := range indices {
			sum = sum*7 + base[i]
		}
		score := int64(sum)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d distinct seed/length pairs × two scalar public APIs", len(rows))
}
