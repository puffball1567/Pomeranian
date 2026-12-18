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

const mapRangesLibrarySource = `
function Score(n:int64):int64{
const xs:Array<{key:string,value:string}> = [{key:"a\0🐱",value:"first-owned-012345678901234567890"},{key:"a\0🐱",value:"last-owned-012345678901234567890"},{key:"b",value:"tail"}];
let table=new Map<string,string>(slice(xs,0,n));const saved=table;let total=0;
for(const {key,value} of table){total+=len(key)*7+len(value);table=mapDelete(table,key);}return total+len(saved)*100+len(table);
}
export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`

func mapRangesScore(n int) int {
	keys := []string{"a\x00🐱", "a\x00🐱", "b"}
	values := []string{"first-owned-012345678901234567890", "last-owned-012345678901234567890", "tail"}
	table := map[string]string{}
	for i := 0; i < collectionOffset(3, int64(n)); i++ {
		table[keys[i]] = values[i]
	}
	total := len(table) * 100
	for key, value := range table {
		total += len(key)*7 + len(value)
	}
	return total
}

func testMapRangesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"table.kirsrc": `export function Make(entries:Array<{key:string,value:string}>):Map<string,string>{return new Map<string,string>(entries);}`,
		"main.kirsrc":  `import {Make} from "./table.kirsrc";function result():int64{const entries:Array<{key:string,value:string}> = [{key:"a",value:"owned-012345678901234567890"}];let table=Make(entries);const changed=arrayWrite(entries,0,{key:"different",value:"other"}).value;let total=0;for(const {key,value} of table){total+=len(key)+len(value);table=mapDelete(table,key);}return total+len(table)+len(arrayRead(changed,0).value.value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", 1+len("owned-012345678901234567890")+len("other")), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func testMapRangesLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), mapRangesLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "range_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "unordered_map") {
			t.Fatal("private Map snapshot exposed in public header")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<range_api::Run(n)<<' '<<runC(n)<<'\n';}`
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
		score := mapRangesScore(n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
