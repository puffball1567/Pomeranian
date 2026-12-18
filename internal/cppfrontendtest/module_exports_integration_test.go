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

func moduleExportLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := moduleExportFiles()
	files["main.kirsrc"] += `export function Run(seed:uint64):int64{const v=Evaluate(seed);return v.score+v.shadow;}export c function runC(seed:uint64):int64{const v=Evaluate(seed);return v.score+v.shadow;}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "module_values"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "module_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testModuleExportLibrary(t *testing.T) {
	artifact, cabi := moduleExportLibrary(t)
	for _, h := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Width", "Local", "std::string"} {
			if strings.Contains(string(h), name) {
				t.Fatal("source-only constant leaked as native public storage", name)
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<module_values::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []uint64{0, 1, 127, 255, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		score := int64(n) + 1 + 584
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func moduleExportFreestandingCPP(t *testing.T) []byte {
	t.Helper()
	files := map[string]string{"config.kirsrc": `export const Base:int64=17;export const Width:int64=3;`, "main.kirsrc": `import {Base,Width} from "./config.kirsrc";export const Shift:int64=Base+Width;function result():int64{return Shift;}`}
	dir := writeSourceModules(t, files)
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<source_fn_0()<<'\\n';}\n")...)
}

func testModuleExportFreestanding(t *testing.T) {
	checkMapNativeModes(t, moduleExportFreestandingCPP(t), "", "20\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
