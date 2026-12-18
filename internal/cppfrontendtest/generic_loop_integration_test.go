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

func TestCPPFrontendGenericLoopModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"items.kirsrc": genericLoopHelpers + `export function copyWords(values:Array<string>):Array<string>{return Relay(values);}export function countWords(values:Array<string>,needle:string):int64{return Count(values,needle);}`,
		"main.kirsrc":  `import {copyWords,countWords} from "./items.kirsrc";function result():int64{const original:Array<string> = ["long-owned-word-012345678901234567890","two","long-owned-word-012345678901234567890"];let copied=copyWords(original);copied=append(copied,"two");return countWords(original,"two")*100+countWords(copied,"two")*10+original.length;}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	original := []string{"long-owned-word-012345678901234567890", "two", "long-owned-word-012345678901234567890"}
	copied := append(handwrittenGenericCopy(original), "two")
	want := handwrittenGenericCount(original, "two")*100 + handwrittenGenericCount(copied, "two")*10 + int64(len(original))
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const genericLoopLibrarySource = genericLoopHelpers + `
function Score(seed:uint64,n:uint32):int64{
 const value=int64(seed);const original:Array<int64> = [value,0,value,-1,1];const values=slice(original,0,int64(n));
 const words:Array<string> = [formatInteger(seed),"",formatInteger(seed)];
 return SumWhile(values,value)+Count(Relay(words),formatInteger(seed))*17;
}
export function Run(seed:uint64,n:uint32):int64{return Score(seed,n);}
export c function runC(seed:uint64,n:uint32):int64{return Score(seed,n);}`

func TestCPPFrontendGenericLoopLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), genericLoopLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "generic_loop")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "template") {
			t.Fatal("private generic storage leaked into public API")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n)std::cout<<generic_loop::Run(seed,n)<<' '<<runC(seed,n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range genericLoopInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		value := int64(row.seed)
		values := []int64{value, 0, value, -1, 1}
		sum := value
		for _, v := range values[:int(row.n)] {
			sum += v
		}
		text := fmt.Sprint(row.seed)
		sum += handwrittenGenericCount(handwrittenGenericCopy([]string{text, "", text}), text) * 17
		fmt.Fprintln(&want, sum, sum)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
