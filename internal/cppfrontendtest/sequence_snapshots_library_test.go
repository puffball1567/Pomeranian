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

func testSequenceSnapshotLibrary(t *testing.T) {
	source := `export function Run(i:int64):string{const xs:Array<string>=[formatInteger(i),"tail\0\xff"];const entries=xs.entries();const keys=xs.keys();const values=xs.values();const item=entries.at(i%5);return (item.ok?"1":"0")+"|"+formatInteger(item.value.index)+"|"+item.value.value+"|"+formatInteger(keys.length)+"|"+values.at(-1).value;}
export c function runC(i:int64):int64{const xs:[2]int64=[40,2];const item=xs.entries().at(i);return (item.ok?item.value.index+item.value.value:0)+xs.keys().length;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "sequence_snapshots"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sequence_snapshots")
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
int main(){std::int64_t n;while(std::cin>>n){WriteText(sequence_snapshots::Run(n));std::cout<<' '<<runC(n)<<" \n";}}`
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
		pos := sequenceReferencePosition("int64", uint64(i%5), 2, true)
		ok, index, value := "0", 0, ""
		if pos >= 0 {
			ok = "1"
			index = pos
			value = []string{fmt.Sprint(i), "tail\x00\xff"}[pos]
		}
		result := fmt.Sprint(ok, "|", index, "|", value, "|2|tail\x00\xff")
		p := sequenceReferencePosition("int64", uint64(i), 2, true)
		scalar := int64(2)
		if p >= 0 {
			scalar += int64(p) + []int64{40, 2}[p]
		}
		fmt.Fprint(&want, collectionToken(result).token, " ", scalar, " \n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
