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

func testMapSnapshotsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"table.kirsrc": `export function keys(table:Map<string,string>):Array<string>{return mapKeys(table);}export function values(table:Map<string,string>):Array<string>{return mapValues(table);}`,
		"main.kirsrc":  `import {keys,values} from "./table.kirsrc";function result():int64{let table=new Map<string,string>();table=mapSet(table,"a\0🐱","long-owned-012345678901234567890");table=mapSet(table,"","tail");const names=keys(table);const words=values(table);table=mapDelete(table,"");let score=0;for(const word of toSorted(words)){score=score*7+len(word);}return score+names.length*100+len(table);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	words := []string{"long-owned-012345678901234567890", "tail"}
	sort.Strings(words)
	score := 0
	for _, word := range words {
		score = score*7 + len(word)
	}
	score += 201
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", score), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const mapSnapshotsLibrarySource = `
function Score(seed:uint64,n:uint32):int64{
 let table=new Map<uint64,uint64>();
 if(n>0){table=mapSet(table,seed,seed);}if(n>1){table=mapSet(table,0,1);}if(n>2){table=mapSet(table,seed,seed+uint64(2));}if(n>3){table=mapSet(table,uint64(-1),3);}if(n>4){table=mapSet(table,1,4);}
 const keys=toSorted(mapKeys(table));const values=toSorted(mapValues(table));const original=table;table=mapDelete(table,seed);let hash=uint64(3);
 for(const key of keys){hash=hash*uint64(7)+key;hash=hash*uint64(7)+mapGet(original,key).value;}for(const value of values){hash=hash*uint64(7)+value;}
 for(const key of toSorted(mapKeys(table))){hash=hash*uint64(7)+key;}return int64(hash);
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func mapSnapshotsScore(row mapSnapshotInput) int64 {
	table := map[uint64]uint64{}
	if row.n > 0 {
		table[row.seed] = row.seed
	}
	if row.n > 1 {
		table[0] = 1
	}
	if row.n > 2 {
		table[row.seed] = row.seed + 2
	}
	if row.n > 3 {
		table[^uint64(0)] = 3
	}
	if row.n > 4 {
		table[1] = 4
	}
	var keys, values []uint64
	for key, value := range table {
		keys = append(keys, key)
		values = append(values, value)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	hash := uint64(3)
	for _, key := range keys {
		hash = hash*7 + key
		hash = hash*7 + table[key]
	}
	for _, value := range values {
		hash = hash*7 + value
	}
	delete(table, row.seed)
	keys = nil
	for key := range table {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, key := range keys {
		hash = hash*7 + key
	}
	return int64(hash)
}

func testMapSnapshotsLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), mapSnapshotsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "snapshot_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "unordered_map") {
			t.Fatal("private snapshot storage escaped header")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<snapshot_api::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		score := mapSnapshotsScore(row)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("96 distinct tuples × two scalar public APIs with private Map/Array snapshots and source-controlled sorted traversal")
}
