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

const guardedCallsScoreSource = `
function Tick(owner:Box<int64>,n:int64):void{boxWrite(owner,boxRead(owner)*7+n);}
function Score(seed:int64,a:boolean,b:boolean):int64{
 let count=box(seed);a?Tick(count,1):Tick(count,2);a&&Tick(count,3);b||Tick(count,4);
 if((a?Tick(count,5):Tick(count,6));b){Tick(count,7);}return boxRead(count);
}`

func guardedCallsScore(seed int64, a, b bool) int64 {
	value := seed
	tick := func(n int64) { value = value*7 + n }
	if a {
		tick(1)
	} else {
		tick(2)
	}
	if a {
		tick(3)
	}
	if !b {
		tick(4)
	}
	if a {
		tick(5)
	} else {
		tick(6)
	}
	if b {
		tick(7)
	}
	return value
}

func testGuardedCallsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"actions.kirsrc": guardedCallsScoreSource + `export function apply(seed:int64,a:boolean,b:boolean):int64{return Score(seed,a,b);}`,
		"main.kirsrc":    `import {apply} from "./actions.kirsrc";function result():int64{return apply(5,true,false)+apply(-7,false,true);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	want := guardedCallsScore(5, true, false) + guardedCallsScore(-7, false, true)
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const guardedCallsLibrarySource = guardedCallsScoreSource + `
export function Run(seed:int64,a:boolean,b:boolean):int64{return Score(seed,a,b);}
export c function runC(seed:int64,a:boolean,b:boolean):int64{return Score(seed,a,b);}`

func testGuardedCallsLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), guardedCallsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "guard_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_owned") || strings.Contains(string(cabi), "kir_owned") {
		t.Fatal("private owner escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t x;bool a,b;while(std::cin>>x>>a>>b)std::cout<<guard_api::Run(x,a,b)<<' '<<runC(x,a,b)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range guardedCallInputs() {
		fmt.Fprintln(&input, row.x, boolDigit(row.a), boolDigit(row.b))
		score := guardedCallsScore(row.x, row.a, row.b)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("1024 distinct tuples × two scalar public APIs with private automatic owners and guarded calls")
}
