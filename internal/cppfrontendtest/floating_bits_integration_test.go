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
	"unsafe"
)

func TestCPPFrontendFloatingBitsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"codec.kirsrc": `export function bits(value:float64):uint64{return bitCast<uint64>(value);}`,
		"main.kirsrc": `import {bits as encode} from "./codec.kirsrc";
function result():int64 {const value=bitCast<float64>(uint64(9223372036854775808));return (encode(value)==uint64(9223372036854775808)?1:0)+sizeOf<float32>()+alignOf<float64>();}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Executable: true, Emit: "cpp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	want := fmt.Sprintln(1 + int64(unsafe.Sizeof(float32(0))) + int64(unsafe.Alignof(float64(0))))
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendFloatingBitsLibrary(t *testing.T) {
	source := floatingBitsSource + `
export function Decode64(bits:uint64):float64{return bitCast<float64>(bits);}
export function Encode64(value:float64):uint64{return bitCast<uint64>(value);}
export c function decode32(bits:uint32):float32{return bitCast<float32>(bits);}
export c function encode32(value:float32):uint32{return bitCast<uint32>(value);}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "codec")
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
#include <iostream>
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b)std::cout<<codec::Encode64(codec::Decode64(a))<<' '<<encode32(decode32(b))<<'\n';}`
	dir := t.TempDir()
	for name, value := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, value := range floatingClassificationInputs() {
		fmt.Fprintln(&input, value.wide, value.narrow)
		fmt.Fprintln(&want, value.wide, value.narrow)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
