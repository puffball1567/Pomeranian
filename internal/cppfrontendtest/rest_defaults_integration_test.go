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

func restDefaultsModuleCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": `function RDHead():string{return "owned-012345678901234567890";}export function RDWords(head:string=RDHead(),tail:string=head,...values:Array<string>):Array<string>{return [head,tail,...values];}`,
		"main.kirsrc":  `import {RDWords as words} from "./words.kirsrc";function result():int64{const source:Array<string> = ["caller"];const defaults=words();const partial=words("short");const full=words("a","b",...source);const changed=arrayWrite(full,0,"changed").value;return len(arrayRead(defaults,0).value)+len(arrayRead(defaults,1).value)+len(arrayRead(partial,1).value)+len(full)*10+len(arrayRead(full,0).value)+len(arrayRead(changed,0).value)+len(arrayRead(source,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return cpp
}

func testRestDefaultsModules(t *testing.T) {
	cpp := restDefaultsModuleCPP(t)
	want := len("owned-012345678901234567890")*2 + len("short") + 3*10 + len("a") + len("changed") + len("caller")
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const restDefaultsLibrarySource = `
function RDWords(xs:Array<string> = ["a\0🐱","owned-012345678901234567890"],count:int64=len(xs),...values:Array<string>):int64{xs=append(xs,"tail");return len(xs)*100+count*10+len(values);}
function RDScore(n:int64):int64{const original:Array<string> = ["a","b","c"];const xs=slice(original,0,n);return RDWords()+RDWords(xs)+RDWords(xs,7,...xs)+len(original)*1000;}
export function Run(n:int64):int64{return RDScore(n);}export c function runC(n:int64):int64{return RDScore(n);}`

func restDefaultsLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	data, diag, err := invokeLibrary(t, buildFrontend(t), restDefaultsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "rest_defaults")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testRestDefaultsLibrary(t *testing.T) {
	artifact, cabi := restDefaultsLibrary(t)
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "$default") {
			t.Fatal("private default/rest transport exposed in public API")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<rest_defaults::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for n := -2; n <= 5; n++ {
		length := collectionOffset(3, int64(n))
		score := 320 + (length+1)*100 + length*10 + (length+1)*100 + 70 + length + 3000
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
