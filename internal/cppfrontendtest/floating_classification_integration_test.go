package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendFloatingClassificationModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"numbers.kirsrc": `export function finite(x:float64):boolean{return isFinite(x);}`,
		"main.kirsrc":    `import {finite} from "./numbers.kirsrc";function result():int64{return (finite(1.25)?1:0)+(signBit(-0.0)?8:0);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "9\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendFloatingClassificationLibrary(t *testing.T) {
	source := floatingClassificationSource + `export function Wide(x:float64):int64{return Classify64(x);}export c function classify_narrow(x:float32):int64{return Classify32(x);}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "classification")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <bit>
#include <iostream>
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b)std::cout<<classification::Wide(std::bit_cast<double>(a))<<' '<<classify_narrow(std::bit_cast<float>(b))<<'\n';}`
	dir := t.TempDir()
	for name, value := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, v := range floatingClassificationInputs() {
		fmt.Fprintln(&input, v.wide, v.narrow)
		fmt.Fprintln(&want, handwrittenFloatingClassification(math.Float64frombits(v.wide)), handwrittenFloatingClassification(float64(math.Float32frombits(v.narrow))))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
