package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func standardTextCompositionFiles() map[string]string {
	return map[string]string{
		"left.kirsrc":  `import {trimAscii as trim,split} from "std/text";export function Left(value:string):Array<string>{return split(trim(value),",");}`,
		"right.kirsrc": `import {cutLast} from "std/text";export function Right(value:string):string{return cutLast(value,",").after;}`,
		"main.kirsrc": `import {Left} from "./left.kirsrc";import {Right} from "./right.kirsrc";import {trimAscii,splitN} from "std/text";import {clamp} from "std/numeric";
function asciiSpace(value:uint8):boolean{return false;}
function Pick(value:string=trimAscii("  default  ")):string{return value;}
function Score(n:int64):int64{
 const value=n<0?"  a, ,b,\0🐱  ":" \t  \n";const parts=Left(value);const original=parts;
 const clean:(value:string)=>string=trimAscii;let total=0;for(const part of parts){total+=len(clean(part));}
 const changed=arrayWrite(parts,0,"changed").value;
 return len(parts)*1000+total+len(Right(value))+len(splitN(value,",",n))*100+len(Pick())*10+clamp(n,-2,3)
 +len(arrayRead(original,0).value)+len(arrayRead(changed,0).value)*2+(asciiSpace(uint8(32))?1:0);
}
function result():int64{return Score(-1);}`,
	}
}

func standardTextScore(n int64) int64 {
	value := " \t  \n"
	if n < 0 {
		value = "  a, ,b,\x00🐱  "
	}
	parts := handwrittenTextSplit(strings.Trim(value, " \t\r\n\v\f"), ",", -1)
	total := 0
	for _, part := range parts {
		total += len(strings.Trim(part, " \t\r\n\v\f"))
	}
	after := ""
	if at := strings.LastIndex(value, ","); at >= 0 {
		after = value[at+1:]
	}
	bounded := n
	if bounded < -2 {
		bounded = -2
	}
	if bounded > 3 {
		bounded = 3
	}
	original := append([]string(nil), parts...)
	changed := append([]string(nil), parts...)
	changed[0] = "changed"
	return int64(len(parts)*1000+total+len(after)+len(handwrittenTextSplit(value, ",", n))*100+len("default")*10+len(original[0])+len(changed[0])*2) + bounded
}

var standardTextIntegrationInputs = []int64{-5, -2, -1, 0, 1, 2, 3, 7}

func standardTextCompositionCPP(t *testing.T) []byte {
	t.Helper()
	m := standardTextModule(t, standardTextCompositionFiles(), "main.kirsrc", sourcecompiler.Options{})
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Score" {
			symbol = f.Symbol
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	return append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", symbol))...)
}

func testStandardTextComposition(t *testing.T) {
	var input, want strings.Builder
	for _, n := range standardTextIntegrationInputs {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, standardTextScore(n))
	}
	checkMapNativeModes(t, standardTextCompositionCPP(t), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func standardTextLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := standardTextCompositionFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "standard_text"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "standard_text")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testStandardTextLibrary(t *testing.T) {
	artifact, cabi := standardTextLibrary(t)
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "std::string") {
			t.Fatal("private text API leaked through scalar public headers")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<standard_text::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range standardTextIntegrationInputs {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, standardTextScore(n), standardTextScore(n))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
