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

func testDynamicValuesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function choose(flag:boolean,left:Array<string>,right:Array<string>):Array<string>{return flag?left:right;}export function ordered(xs:Array<string>):Array<string>{return toSorted(xs);}`,
		"main.kirsrc":  `import {choose,ordered} from "./words.kirsrc";function result():int64{const left:Array<string> = ["z-owned-012345678901234567890","", "a\0🐱"];const right:Array<string> = ["other"];const picked=choose(true,left,right);const sorted=ordered(picked);const changed=arrayWrite(sorted,0,"changed-owned-012345678901234567890").value;let hash=0;for(const v of sorted){hash=hash*7+len(v);}return hash+len(arrayRead(changed,0).value)+len(arrayRead(picked,0).value)+len(arrayRead(left,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	left := []string{"z-owned-012345678901234567890", "", "a\x00🐱"}
	ordered := append([]string(nil), left...)
	sort.Strings(ordered)
	hash := 0
	for _, v := range ordered {
		hash = hash*7 + len(v)
	}
	want := hash + len("changed-owned-012345678901234567890") + len(left[0])*2
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicValuesLibrarySource = `
function Score(seed:uint64,n:uint32,flag:boolean):int64{
 const left:Array<uint64> = [seed,0,seed,uint64(-1),1];const right:Array<uint64> = [1,seed,0];
 const chosen=flag?slice(left,0,int64(n)):right;const sorted=toSorted(chosen);const changed=arrayWrite(sorted,0,seed+uint64(1)).value;
 let hash=uint64(3);for(const v of sorted){hash=hash*uint64(7)+v;}for(const v of changed){hash=hash*uint64(7)+v;}for(const v of chosen){hash=hash*uint64(7)+v;}
 return int64(hash);
}
export function Run(seed:uint64,n:uint32,flag:boolean):int64{return Score(seed,n,flag);}
export c function runC(seed:uint64,n:uint32,flag:boolean):int64{return Score(seed,n,flag);}`

func testDynamicValuesLibrary(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicValuesLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "values_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private array storage exposed")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;bool flag;while(std::cin>>seed>>n>>flag)std::cout<<values_api::Run(seed,n,flag)<<' '<<runC(seed,n,flag)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := genericLoopInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n, boolDigit(row.missing))
		left := []uint64{row.seed, 0, row.seed, ^uint64(0), 1}
		right := []uint64{1, row.seed, 0}
		chosen := append([]uint64(nil), right...)
		if row.missing {
			chosen = append([]uint64(nil), left[:row.n]...)
		}
		ordered := append([]uint64(nil), chosen...)
		sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
		changed := append([]uint64(nil), ordered...)
		if len(changed) > 0 {
			changed[0] = row.seed + 1
		}
		hash := uint64(3)
		for _, xs := range [][]uint64{ordered, changed, chosen} {
			for _, v := range xs {
				hash = hash*7 + v
			}
		}
		fmt.Fprintln(&want, int64(hash), int64(hash))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d distinct tuples × two scalar public APIs with private conditional/sorted arrays", len(rows))
}
