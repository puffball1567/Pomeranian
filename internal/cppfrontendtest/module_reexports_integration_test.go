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

func moduleReexportLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	return emitModuleReexportLibrary(t, moduleReexportFiles())
}

func emitModuleReexportLibrary(t *testing.T, files map[string]string) (kir.LibraryArtifact, []byte) {
	t.Helper()
	for _, name := range []string{"export function Run", "export c function runC"} {
		files["main.kirsrc"] += name + `(seed:uint64):int64{return Evaluate(seed).score+Forward(int64(seed))+Bounded(int64(seed))+len(ModuleText(seed));}`
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "barrel_values"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "barrel_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testModuleReexportLibrary(t *testing.T) {
	artifact, cabi := moduleReexportLibrary(t)
	checkModuleReexportLibrary(t, artifact, cabi)
}

func checkModuleReexportLibrary(t *testing.T, artifact kir.LibraryArtifact, cabi []byte) {
	t.Helper()
	for _, header := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Advance", "Twice", "OtherSize", "std::string"} {
			if strings.Contains(string(header), name) {
				t.Fatal("source re-export leaked as native public API", name)
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<barrel_values::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []uint64{0, 1, 127, 255, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		text := fmt.Sprint(seed) + "|" + exportConstantText
		score := int64(584) + int64(seed)*3 + moduleReexportClamp(int64(seed)) + int64(len(text))
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func moduleReexportFreestandingFiles() map[string]string {
	return map[string]string{
		"config.kirsrc": `export const Base:int64=17;export const Width:int64=3;export function Add(value:int64=Base):int64{return value+Width;}`,
		"api.kirsrc":    `export {Base as Start,Width as Count,Add as Apply} from "./config.kirsrc";`,
		"main.kirsrc":   `import {Start,Count,Apply} from "./api.kirsrc";export const N:int64=Start+Count;function result():int64{return Apply()+N;}`,
	}
}

func moduleReexportFreestandingCPP(t *testing.T) []byte {
	t.Helper()
	return emitModuleReexportFreestanding(t, moduleReexportFreestandingFiles())
}

func emitModuleReexportFreestanding(t *testing.T, files map[string]string) []byte {
	t.Helper()
	dir := writeSourceModules(t, files)
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<source_fn_0()<<'\\n';}\n")...)
}

func testModuleReexportFreestanding(t *testing.T) {
	checkMapNativeModes(t, moduleReexportFreestandingCPP(t), "", fmt.Sprintln((17+3)*2), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
