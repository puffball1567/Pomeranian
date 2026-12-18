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

func genericDefaultsModuleCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": genericDefaultsHelpers + `export function Words(values:Array<string> = [],n:int64=GDCount<string>()):Array<string>{const clone=GDValue(values);return GDCollect("head","head",...GDStep(clone,n-1));}`,
		"main.kirsrc":  `import {Words as words} from "./words.kirsrc";function result():int64{const original:Array<string>=["owned-012345678901234567890","second"];const empty=words();const copied=words(original);const changed=arrayWrite(copied,0,"changed").value;return len(empty)*1000+len(copied)*100+len(arrayRead(original,0).value)+len(arrayRead(copied,0).value)+len(arrayRead(changed,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return cpp
}

func testGenericDefaultsModules(t *testing.T) {
	cpp := genericDefaultsModuleCPP(t)
	original := []string{"owned-012345678901234567890", "second"}
	copied := append([]string{"head", "head"}, handwrittenGenericRest(original...)...)
	changed := handwrittenGenericRest(copied...)
	changed[0] = "changed"
	want := 2*1000 + len(copied)*100 + len(original[0]) + len(copied[0]) + len(changed[0])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const genericDefaultsLibrarySource = genericDefaultsHelpers + `
function GDScore(n:int64):int64{const original:Array<string>=["a\0🐱","owned-012345678901234567890","third"];const xs=slice(original,0,n);const copied=GDRelay(xs);return len(GDStep(copied))*100+len(GDEmpty<string>())+GDCount<string>()+GDCount<string>(3,...xs)*10+len(original)+(GDEqual("second")?7:0)+int64(GDSum(int8(n)));}
export function Run(n:int64):int64{return GDScore(n);}export c function runC(n:int64):int64{return GDScore(n);}`

func genericDefaultsLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	data, diag, err := invokeLibrary(t, buildFrontend(t), genericDefaultsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "generic_defaults")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testGenericDefaultsLibrary(t *testing.T) {
	artifact, cabi := genericDefaultsLibrary(t)
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "template") {
			t.Fatal("private generic defaults exposed in scalar API")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<generic_defaults::Run(n)<<' '<<runC(n)<<'\n';}`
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
		score := 41 + 110*length + int(int8(n)+int8(n))
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
