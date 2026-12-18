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

func TestCPPFrontendOutputStringsLibrary(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout_status.c", "testdata/out_string.cpp")
	source := `import cpp {Readbool3,Readvoid3} from "output";
type Batch={text:string;copy:string;written:uint32;ready:boolean;flags:[3]boolean};
export function Read(input:string,code:boolean,mode:int32):{status:boolean;value:Batch}{return Readbool3(input,code,mode);}
export function Fill(input:string,mode:int32):Batch{return Readvoid3(input,mode);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "api", CPPBindings: writeOutCatalog(t, outputStringBindings())})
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
	if strings.Contains(string(artifact.Header), "out_string") {
		t.Fatal("native fixture leaked into public header")
	}
	client := `#include "library.hpp"
#include "out_string.cpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x){
const auto input=std::string(96,'q')+std::to_string(x)+std::string("\0\xff",2);
for(std::int32_t mode=0;mode<3;++mode){for(bool code:{false,true}){
auto r=sample::Read(input,code,mode);const auto saved=r;const auto plain=sample::Fill(input,mode);
r.value.text="modified";r.value.copy.clear();r.value.flags[0]=!r.value.flags[0];
std::cout<<saved.status;std::cout.write(saved.value.text.data(),saved.value.text.size());std::cout<<'|';
std::cout.write(saved.value.copy.data(),saved.value.copy.size());std::cout<<'|'<<saved.value.ready;
for(bool flag:saved.value.flags)std::cout<<flag;std::cout<<saved.value.written<<'|';
std::cout.write(plain.text.data(),plain.text.size());std::cout<<'|';std::cout.write(plain.copy.data(),plain.copy.size());std::cout<<'|';
}}
std::cout.write(input.data(),input.size());std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"out_string.hpp", "out_string.cpp"} {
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
		word := strings.Repeat("q", 96) + fmt.Sprint(x) + "\x00\xff"
		for mode := 0; mode < 3; mode++ {
			value, copy := "", ""
			if mode == 0 {
				value, copy = word+"\x00\xff!", word+":copy"
			} else if mode == 2 {
				value = word
			}
			for _, code := range []bool{false, true} {
				fmt.Fprintf(&want, "%s%s|%s|%s%s%d|%s|%s|", boolFlag(code), value, copy, boolFlag(mode == 0), boolBits([3]bool{mode == 0, mode == 0, mode != 1}), len(value), value, copy)
			}
		}
		want.WriteString(word + "\n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	if !t.Failed() {
		t.Log("203 inputs in the native matrix (see per-mode pass/skip results) match handwritten Go through separately compiled owning-string output APIs")
	}
}
