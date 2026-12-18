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

func testDynamicSpliceModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `function Replace<T>(xs:Array<T>,value:T):Array<T>{return toSpliced(xs,-2,1,value);}export function update(xs:Array<string>):Array<string>{return Replace(xs,"new-owned-012345678901234567890");}`,
		"main.kirsrc":  `import {update} from "./words.kirsrc";function result():int64{const xs:Array<string> = ["first-owned-012345678901234567890","","third\0🐱"];const changed=update(xs);let total=0;for(const word of changed){total=total*7+len(word);}return total+len(arrayRead(xs,1).value)+len(arrayRead(xs,2).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	xs := []string{"first-owned-012345678901234567890", "", "third\x00🐱"}
	changed := spliceReference(xs, -2, 1, "new-owned-012345678901234567890")
	want := 0
	for _, word := range changed {
		want = want*7 + len(word)
	}
	want += len(xs[1]) + len(xs[2])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicSpliceLibrarySource = `
function Score(seed:uint64,n:uint32,start:int64,count:int64):int64{
 const base:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(base,0,int64(n));let hash=uint64(3);
 const deleted=toSpliced(xs,start,count);for(const value of deleted){hash=hash*uint64(7)+value;}
 const inserted=toSpliced(xs,start,0,seed+uint64(17),seed);for(const value of inserted){hash=hash*uint64(7)+value;}
 const replaced=toSpliced(xs,start,count,seed+uint64(17),seed);for(const value of replaced){hash=hash*uint64(7)+value;}
 for(const value of xs){hash=hash*uint64(7)+value;}return int64(hash);
}
export function Run(seed:uint64,n:uint32,start:int64,count:int64):int64{return Score(seed,n,start,count);}
export c function runC(seed:uint64,n:uint32,start:int64,count:int64):int64{return Score(seed,n,start,count);}`

func testDynamicSpliceLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicSpliceLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "splice_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private dynamic storage escaped public headers")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;std::int64_t start,count;while(std::cin>>seed>>n>>start>>count)std::cout<<splice_api::Run(seed,n,start,count)<<' '<<runC(seed,n,start,count)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := spliceInputs()
	for _, row := range rows {
		input.WriteString(spliceInputText(row))
		xs := []uint64{row.seed, 0, row.seed, ^uint64(0), 1}
		xs = xs[:row.n]
		hash := uint64(3)
		for _, values := range [][]uint64{spliceReference(xs, row.start, row.count), spliceReference(xs, row.start, 0, row.seed+17, row.seed), spliceReference(xs, row.start, row.count, row.seed+17, row.seed), xs} {
			for _, value := range values {
				hash = hash*7 + value
			}
		}
		fmt.Fprintln(&want, int64(hash), int64(hash))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d tuples × two scalar public APIs; separately compiled library/client and private vector storage", len(rows))
}
