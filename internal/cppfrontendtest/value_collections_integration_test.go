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

const valueCollectionsLibrarySource = `
function Score(n:int64):int64{
const all:Array<{key:string,value:string}> = [{key:"a\0🐱",value:"first-owned-012345678901234567890"},{key:"a\0🐱",value:"last-owned-012345678901234567890"},{key:"b",value:"tail"}];
const entries=slice(all,0,n);let table=mapFromEntries(entries);const saved=mapEntries(table);table=mapDelete(table,"a\0🐱");let score=0;
for(const {key,value} of toSortedBy(saved,(entry:{key:string,value:string}):string=>entry.key)){score=score*7+len(key)+len(value);}return score+len(table)*100;
}
export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}
function result():int64{return 0;}`

func valueCollectionsScore(n int) int {
	keys := []string{"a\x00🐱", "a\x00🐱", "b"}
	values := []string{"first-owned-012345678901234567890", "last-owned-012345678901234567890", "tail"}
	table := map[string]string{}
	for i := 0; i < collectionOffset(3, int64(n)); i++ {
		table[keys[i]] = values[i]
	}
	score := 0
	for _, key := range []string{"a\x00🐱", "b"} {
		if value, ok := table[key]; ok {
			score = score*7 + len(key) + len(value)
		}
	}
	delete(table, "a\x00🐱")
	return score + len(table)*100
}

func testValueCollectionsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"entries.kirsrc": `export function Copy(xs:Array<{key:string,value:string}>):Array<{key:string,value:string}>{return mapEntries(mapFromEntries(xs));}`,
		"main.kirsrc":    `import {Copy} from "./entries.kirsrc";function result():int64{const xs:Array<{key:string,value:string}> = [{key:"a",value:"owned-012345678901234567890"}];const saved=Copy(xs);const changed=arrayWrite(xs,0,{key:"b",value:"different"}).value;const item=arrayRead(saved,0).value;return len(item.key)+len(item.value)+len(arrayRead(changed,0).value.value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", 1+len("owned-012345678901234567890")+len("different")), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func testValueCollectionsLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), valueCollectionsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "entries_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "unordered_map") {
			t.Fatal("private collection exposed in public header")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<entries_api::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for n := -2; n <= 5; n++ {
		fmt.Fprintln(&input, n)
		score := valueCollectionsScore(n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
