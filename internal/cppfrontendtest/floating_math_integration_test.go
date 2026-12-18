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

func TestCPPFrontendFloatingMathModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"numbers.kirsrc": `export function clamped(value:float32):float32{return max(0.0,min(round(value),3));}`,
		"main.kirsrc": `import {clamped as snap} from "./numbers.kirsrc";
function result():int64{return tryInteger<int64>(snap(float32(3.75))+snap(float32(-1.25))).value;}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "3\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendFloatingMathLibrary(t *testing.T) {
	source := `export function Wide(a:float64,b:float64):float64{return min(round(a),ceil(b));}
export c function narrow(a:float32,b:float32):float32{return max(floor(a),trunc(b));}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "mathapi")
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
#include <cmath>
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t c,d;while(std::cin>>a>>b>>c>>d){
 const auto wide=mathapi::Wide(std::bit_cast<double>(a),std::bit_cast<double>(b));
 const auto small=narrow(std::bit_cast<float>(c),std::bit_cast<float>(d));
 std::cout<<(std::isnan(wide)?std::uint64_t{0x7ff8000000000000}:std::bit_cast<std::uint64_t>(wide))<<' '
 <<(std::isnan(small)?std::uint32_t{0x7fc00000}:std::bit_cast<std::uint32_t>(small))<<'\n';}}`
	dir := t.TempDir()
	for name, value := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, v := range floatingMathInputs() {
		fmt.Fprintln(&input, v.a, v.b, v.c, v.d)
		wide := min(math.Round(math.Float64frombits(v.a)), math.Ceil(math.Float64frombits(v.b)))
		small := max(float32(math.Floor(float64(math.Float32frombits(v.c)))), float32(math.Trunc(float64(math.Float32frombits(v.d)))))
		fmt.Fprintln(&want, floatingMathBits64(wide), floatingMathBits32(small))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
