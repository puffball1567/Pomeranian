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

func TestCPPFrontendBooleanLibrary(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout_status.c", "testdata/boolean_api.cpp")
	source := `import cpp {PBool,FPlain,Word,Vbool,FieldsStatus} from "output";
export function Change(input:boolean,replacement:boolean,code:boolean,mode:int32):{status:boolean;value:boolean}{return PBool(input,replacement,code,mode);}
export function Fill(input:[3]boolean,replacement:boolean,mode:int32):[3]boolean{return FPlain(input,replacement,mode);}
export function Text(input:string,replacement:string,code:boolean,mode:int32):{status:boolean;value:string}{return Word(input,replacement,code,mode);}
export function Read(input:boolean,code:boolean,mode:int32):{status:boolean;value:boolean}{return Vbool(input,code,mode);}
export function Fields(input:boolean,code:boolean,mode:int32):{status:boolean;value:{mask:[3]boolean;ready:boolean;tag:uint8}}{return FieldsStatus(input,code,mode);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "api", CPPBindings: writeOutCatalog(t, booleanBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "std::span") || strings.Contains(string(artifact.Header), "boolean_api") {
		t.Fatal("native types leaked into public header")
	}
	client := `#include "library.hpp"
#include "boolean_api.cpp"
#include <iostream>
int main() {
  std::int64_t x;
  while(std::cin >> x) {
    const bool input=x<0, replacement=x%2==0;
    const std::array<bool,3> original{input,true,x==0};
    const auto word=std::to_string(x)+std::string("\0Z",2);
    for(std::int32_t mode=0;mode<3;++mode) {
      for(bool code:{false,true}) {
        const auto scalar=sample::Change(input,replacement,code,mode);
        const auto array=sample::Fill(original,replacement,mode);
        const auto text=sample::Text(word,word+"!",code,mode);
        const auto read=sample::Read(replacement,code,mode);
        auto fields=sample::Fields(replacement,code,mode);
        const auto saved=fields;
        fields.status=!code; fields.value.mask[0]=!fields.value.mask[0];
        std::cout<<scalar.status<<scalar.value;
        for(bool v:array)std::cout<<v;
        std::cout<<text.status;
        std::cout.write(text.value.data(),static_cast<std::streamsize>(text.value.size()));
        std::cout<<'|'<<read.status<<read.value<<saved.status;
        for(bool v:saved.value.mask)std::cout<<v;
        std::cout<<saved.value.ready<<unsigned(saved.value.tag)<<'|';
      }
    }
    std::cout<<input;
    for(bool v:original)std::cout<<v;
    std::cout.write(word.data(),static_cast<std::streamsize>(word.size()));
    std::cout<<'\n';
  }
}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"boolean_api.hpp", "boolean_api.cpp", "inout_status.hpp", "inout_status.cpp"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-1 << 63, 1<<63 - 1}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		flag, replacement := x < 0, x%2 == 0
		word := fmt.Sprint(x) + "\x00Z"
		for mode := 0; mode < 3; mode++ {
			for _, code := range []bool{false, true} {
				v := flag
				if mode != 1 {
					v = replacement
				}
				array := [3]bool{flag, true, x == 0}
				if mode != 1 {
					array[0] = replacement
				}
				if mode == 0 {
					array[1], array[2] = replacement, replacement
				}
				text := word
				if mode != 1 {
					text += "!"
				}
				mask := [3]bool{mode == 0 && replacement, mode == 0 && replacement, mode != 1 && replacement}
				ready := mode == 0 && replacement
				tag := []uint8{13, 0, 29}[mode]
				want.WriteString(boolFlag(code) + boolFlag(v) + boolBits(array) + boolFlag(code) + text + "|" + boolFlag(code) + boolFlag(mode != 1 && replacement) + boolFlag(code) + boolBits(mask) + boolFlag(ready) + fmt.Sprint(tag) + "|")
			}
		}
		want.WriteString(boolFlag(flag) + boolBits([3]bool{flag, true, x == 0}) + word + "\n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	if !t.Failed() {
		t.Log("203 inputs in the native matrix (see per-mode pass/skip results) match handwritten Go through separately compiled Boolean public APIs")
	}
}
