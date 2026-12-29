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

func TestCPPFrontendDynamicCollectionsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"items.kirsrc": `export function make():Array<string>{return ["one","two","one"];}
export function tail(values:Array<string>):Array<string>{return toReversed(slice(values,-2));}`,
		"main.kirsrc": `import {make,tail as reverseTail} from "./items.kirsrc";
function result():int64{const original=make();const tail=reverseTail(original);return original.length*100+tail.length*10+indexOf(tail,"one")+lastIndexOf(original,"one");}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "322\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicCollectionLibrarySource = `
function Score(seed:uint64,start:int64,end:int64):int64 {
 const value=int64(seed);const original:Array<int64> = [value,0,value,-1,1];
 const values=slice(toReversed(original),start,end);let sum:int64=0;
 for(let i=0;i<values.length;i++){sum+=arrayRead(values,i).value;}
 return sum+values.length*17+indexOf(original,value,start)*31+lastIndexOf(original,value,end)*43+(includes(original,value,start)?101:0);
}
export function Run(seed:uint64,start:int64,end:int64):int64{return Score(seed,start,end);}
export c function runC(seed:uint64,start:int64,end:int64):int64{return Score(seed,start,end);}`

func handwrittenCollectionScore(row collectionInput) int64 {
	value := int64(row.seed)
	original := []collectionValue{collectionToken(value), collectionToken(int64(0)), collectionToken(value), collectionToken(int64(-1)), collectionToken(int64(1))}
	reversed := append([]collectionValue(nil), original...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	part := collectionSlice(reversed, row.start, row.end)
	var sum int64
	for _, v := range part {
		sum += v.value.(int64)
	}
	index, last := collectionFind(original, collectionToken(value), row.start, false), collectionFind(original, collectionToken(value), row.end, true)
	flag := int64(0)
	if index >= 0 {
		flag = 101
	}
	return sum + int64(len(part))*17 + index*31 + last*43 + flag
}
func TestCPPFrontendDynamicCollectionsLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicCollectionLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "collections")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private vector representation escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::int64_t start,end;while(std::cin>>seed>>start>>end)std::cout<<collections::Run(seed,start,end)<<' '<<runC(seed,start,end)<<'\n';}`
	dir := t.TempDir()
	for name, value := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range collectionInputs() {
		fmt.Fprintln(&input, row.seed, row.start, row.end)
		score := handwrittenCollectionScore(row)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
