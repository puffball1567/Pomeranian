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

func testDynamicExtractModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `export function first(xs:Array<string>):Array<string>{return arrayShift(xs).rest;}export function last(xs:Array<string>):Array<string>{return arrayPop(xs).rest;}export function remove(xs:Array<string>,index:int8):Array<string>{return arrayRemoveAt(xs,index).rest;}`,
		"main.kirsrc":  `import {first,last,remove} from "./words.kirsrc";function result():int64{const xs:Array<string> = ["first-owned-012345678901234567890","","third\0🐱"];const a=first(xs);const b=last(a);const c=remove(xs,int8(1));const changed=arrayWrite(b,0,"changed-owned-012345678901234567890").value;let score=0;for(const word of c){score=score*7+len(word);}return score+len(arrayRead(changed,0).value)+len(arrayRead(b,0).value)+len(arrayRead(a,1).value)+len(arrayRead(xs,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	xs := []string{"first-owned-012345678901234567890", "", "third\x00🐱"}
	want := len(xs[0])*7 + len(xs[2]) + len("changed-owned-012345678901234567890") + len(xs[2]) + len(xs[0])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const dynamicExtractLibrarySource = `
function Score(seed:uint64,n:uint32,index:int64):int64{
 const base:Array<uint64> = [seed,0,seed,uint64(-1),1];const xs=slice(base,0,int64(n));
 const a=arrayPop(xs);const b=arrayShift(xs);const c=arrayRemoveAt(xs,index);let hash=uint64(3);
 hash=hash*uint64(7)+(a.ok?uint64(1):uint64(0));hash=hash*uint64(7)+a.value;for(const v of a.rest){hash=hash*uint64(7)+v;}
 hash=hash*uint64(7)+(b.ok?uint64(1):uint64(0));hash=hash*uint64(7)+b.value;for(const v of b.rest){hash=hash*uint64(7)+v;}
 hash=hash*uint64(7)+(c.ok?uint64(1):uint64(0));hash=hash*uint64(7)+c.value;for(const v of c.rest){hash=hash*uint64(7)+v;}
 for(const v of xs){hash=hash*uint64(7)+v;}return int64(hash);
}
export function Run(seed:uint64,n:uint32,index:int64):int64{return Score(seed,n,index);}
export c function runC(seed:uint64,n:uint32,index:int64):int64{return Score(seed,n,index);}`

func testDynamicExtractLibrary(t *testing.T) {
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicExtractLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "extract_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "vector") || strings.Contains(string(cabi), "vector") {
		t.Fatal("private extraction storage exposed")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <bit>
#include <iostream>
int main(){std::uint64_t seed,index;std::uint32_t n;while(std::cin>>seed>>n>>index)std::cout<<extract_api::Run(seed,n,std::bit_cast<std::int64_t>(index))<<' '<<runC(seed,n,std::bit_cast<std::int64_t>(index))<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range extractInputs() {
		fmt.Fprintln(&input, row.seed, row.n, row.index)
		values := collectionFixtures()[7].values(row.seed)[:row.n]
		zero := collectionToken(uint64(0))
		hash := uint64(3)
		for _, index := range []int{len(values) - 1, 0, extractPosition("int64", row.index, len(values))} {
			ok, value, rest := extractReference(values, index, zero)
			hash = hash*7 + uint64(boolDigit(ok))
			hash = hash*7 + value.value.(uint64)
			for _, v := range rest {
				hash = hash*7 + v.value.(uint64)
			}
		}
		for _, v := range values {
			hash = hash*7 + v.value.(uint64)
		}
		fmt.Fprintln(&want, int64(hash), int64(hash))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("1024 distinct tuples × two scalar public APIs with private extraction records and owning remainders")
}
