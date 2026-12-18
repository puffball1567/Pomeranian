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

func textBuilderCompositionFiles() map[string]string {
	return map[string]string{
		"pieces.kirsrc": `import {split,trimAscii} from "std/text";export function Parts(value:string):Array<string>{return split(trimAscii(value),",");}`,
		"main.kirsrc": `import {Parts} from "./pieces.kirsrc";import {join as combine,toLowerAscii,toUpperAscii} from "std/text";
function Pick(value:string=toLowerAscii("DeFaUlT")):string{return value;}
function Score(n:int64):int64{
 const text=n<0?" aB, C\0🐱, ":"";let parts=Parts(text);const original=parts;const saved=combine(parts,"|");
 parts=arrayWrite(parts,0,"changed").value;const f:(value:string)=>string=toUpperAscii;
 return len(saved)*1000+len(combine(parts))*100+len(combine(original))*10+len(f(Pick()))+len(toLowerAscii(saved))+len(toUpperAscii(saved));
}
function result():int64{return Score(1);}`,
	}
}

func textBuilderScore(n int64) int64 {
	text := ""
	if n < 0 {
		text = " aB, C\x00🐱, "
	}
	parts := handwrittenTextSplit(strings.Trim(text, " \t\r\n\v\f"), ",", -1)
	original := append([]string(nil), parts...)
	saved := strings.Join(parts, "|")
	parts[0] = "changed"
	return int64(len(saved)*1000 + len(strings.Join(parts, ""))*100 + len(strings.Join(original, ""))*10 + len(asciiTextCase("default", true)) + len(asciiTextCase(saved, false)) + len(asciiTextCase(saved, true)))
}

func textBuilderCompositionCPP(t *testing.T) []byte {
	t.Helper()
	m := standardTextModule(t, textBuilderCompositionFiles(), "main.kirsrc", sourcecompiler.Options{})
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

func testTextBuilderComposition(t *testing.T) {
	var input, want strings.Builder
	for _, n := range standardTextIntegrationInputs {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, textBuilderScore(n))
	}
	checkMapNativeModes(t, textBuilderCompositionCPP(t), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func textBuilderLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := textBuilderCompositionFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "text_builders"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "text_builders")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testTextBuilderLibrary(t *testing.T) {
	artifact, cabi := textBuilderLibrary(t)
	for _, h := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(h), "std::string") || strings.Contains(string(h), "vector") {
			t.Fatal("private text buffers exposed in scalar ABI")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<text_builders::Run(n)<<' '<<runC(n)<<'\n';}`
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
		fmt.Fprintln(&want, textBuilderScore(n), textBuilderScore(n))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
