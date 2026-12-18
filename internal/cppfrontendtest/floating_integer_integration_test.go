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

func TestCPPFrontendFloatingIntegerModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"numbers.kirsrc": `export function convert(value:float64):{ok:boolean,value:int16}{return tryInteger<int16>(value);}`,
		"main.kirsrc": `import {convert as integer} from "./numbers.kirsrc";
function result():int64{const a=integer(-32768.75);const b=integer(32768.0);const c=tryInteger<uint8>(-0.75);
return (a.ok?int64(a.value):1)+(!b.ok?10:0)+int64(b.value)+(c.ok?100:0)+int64(c.value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	_, a := handwrittenFloatingInteger(-32768.75, 16, true)
	if a != "-32768" {
		t.Fatal("unexpected Go reference", a)
	}
	checkMapNativeModes(t, cpp, "", "-32658\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
}

func TestCPPFrontendFloatingIntegerLibrary(t *testing.T) {
	source := `
export function Unsigned(value:float64):{ok:boolean,value:uint64}{return tryInteger<uint64>(value);}
export c function signed_ok(value:float32):boolean{return tryInteger<int64>(value).ok;}
export c function signed_value(value:float32):int64{return tryInteger<int64>(value).value;}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "conversion")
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
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){
 const auto r=conversion::Unsigned(std::bit_cast<double>(a));const float value=std::bit_cast<float>(b);
 std::cout<<r.ok<<' '<<r.value<<' '<<int(signed_ok(value))<<' '<<signed_value(value)<<'\n';}}`
	dir := t.TempDir()
	for name, value := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, v := range floatingIntegerInputs() {
		fmt.Fprintln(&input, v.wide, v.narrow)
		wideOK, wide := handwrittenFloatingInteger(math.Float64frombits(v.wide), 64, false)
		narrowOK, narrow := handwrittenFloatingInteger(float64(math.Float32frombits(v.narrow)), 64, true)
		a, b := 0, 0
		if wideOK {
			a = 1
		}
		if narrowOK {
			b = 1
		}
		fmt.Fprintln(&want, a, wide, b, narrow)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
