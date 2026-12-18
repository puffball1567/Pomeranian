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

func testIntegerNumberTheoryLibrary(t *testing.T) {
	source := `export function Run(x:int64):string{const g=tryGcd(x,42);const l=tryLcm(x,42);const values:[5]uint64=[uint64(midpoint(x,42)),g.ok?uint64(1):uint64(0),uint64(g.value),l.ok?uint64(1):uint64(0),uint64(l.value)];return values.map((v:uint64):string=>formatInteger(v)).join("|");}export c function common(x:int64):int64{return tryGcd(x,18).value;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "integer_number_theory"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "integer_number_theory")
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
int main(){std::int64_t x;while(std::cin>>x){WriteText(integer_number_theory::Run(x));std::cout<<' '<<common(x)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, x := range []int64{-1 << 63, -256, -128, -1, 0, 1, 2, 6, 7, 42, 127, 256, 1<<63 - 1} {
		fmt.Fprintln(&input, x)
		values := integerNumberTheoryExpected(uint64(x), 42, 64, true)
		common := integerNumberTheoryExpected(uint64(x), 18, 64, true)[2]
		fmt.Fprintln(&want, collectionToken(strings.Join(values, "|")).token, common)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
