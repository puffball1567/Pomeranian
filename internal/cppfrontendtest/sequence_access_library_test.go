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

func testSequenceLibrary(t *testing.T) {
	source := `export function Run(i:int64):string{const xs:Array<string>=["owned-012345678901234567890","tail\0\xff"];const a=xs.at(i);const b="A\0\xffZ".read(i);const table=new Map<string,int64>().set("x",i);
return (a.ok?"1":"0")+"|"+a.value+"|"+(b.ok?"1":"0")+"|"+formatInteger(uint64(b.value))+"|"+formatInteger(xs.length)+"|"+formatInteger(table.size);}
export c function runC(i:int64):int64{const xs:[3]int64=[40,1,2];const item=xs.at(i);return (item.ok?item.value:0)+xs.length;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "sequence_values"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sequence_values")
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
static void WriteText(const std::string& value){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t n;while(std::cin>>n){WriteText(sequence_values::Run(n));std::cout<<' '<<runC(n)<<" \n";}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, i := range []int64{-1 << 63, -255, -4, -3, -2, -1, 0, 1, 2, 3, 4, 255, 1<<63 - 1} {
		fmt.Fprintln(&input, i)
		a := sequenceReferencePosition("int64", uint64(i), 2, true)
		ok, value := "0", ""
		if a >= 0 {
			ok = "1"
			value = []string{"owned-012345678901234567890", "tail\x00\xff"}[a]
		}
		b := sequenceReferencePosition("int64", uint64(i), 4, false)
		byteOK, byteValue := "0", 0
		if b >= 0 {
			byteOK = "1"
			byteValue = int("A\x00\xffZ"[b])
		}
		result := fmt.Sprint(ok, "|", value, "|", byteOK, "|", byteValue, "|2|1")
		c := sequenceReferencePosition("int64", uint64(i), 3, true)
		scalar := int64(3)
		if c >= 0 {
			scalar += []int64{40, 1, 2}[c]
		}
		fmt.Fprint(&want, collectionToken(result).token, " ", scalar, " \n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
