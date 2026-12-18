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

func integerAlignmentLibraryInputs() [][2]uint64 {
	return [][2]uint64{{0, 0}, {0, 1}, {1, 3}, {37, 16}, {48, 16}, {255, 2}, {256, 256}, {1 << 63, 1 << 63}, {1<<63 + 1, 1 << 63}, {^uint64(0), 1}, {^uint64(0), 2}, {^uint64(0), ^uint64(0)}, {^uint64(0) - 15, 16}}
}

func testIntegerAlignmentLibrary(t *testing.T) {
	source := `export function Run(n:uint64,a:uint64):string{const c=tryBitCeil(n);const up=tryAlignUp(n,a);const down=tryAlignDown(n,a);const values:[7]uint64=[c.ok?uint64(1):uint64(0),c.value,up.ok?uint64(1):uint64(0),up.value,down.ok?uint64(1):uint64(0),down.value,isAligned(n,a)?uint64(1):uint64(0)];return values.map((v:uint64):string=>formatInteger(v)).join("|");}export c function alignedSize(n:uint64,a:uint64):uint64{return tryAlignUp(n,a).value;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "integer_alignment"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "integer_alignment")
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
int main(){std::uint64_t n,a;while(std::cin>>n>>a){WriteText(integer_alignment::Run(n,a));std::cout<<' '<<alignedSize(n,a)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, row := range integerAlignmentLibraryInputs() {
		values := integerAlignmentExpected(row[0], row[1], 64)
		fmt.Fprintln(&input, row[0], row[1])
		fmt.Fprintln(&want, collectionToken(strings.Join(values, "|")).token, values[3])
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
