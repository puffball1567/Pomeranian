package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func testIntegerConversionLibrary(t *testing.T) {
	source := `export function Run(x:int64):string{const checked=tryInteger<uint8>(x);return (checked.ok?"1":"0")+"|"+formatInteger(checked.value)+"|"+formatInteger(saturatingInteger<uint8>(x));}export c function narrow(x:int64):int64{return int64(saturatingInteger<int16>(x));}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "integer_conversion"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "integer_conversion")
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
int main(){std::int64_t x;while(std::cin>>x){WriteText(integer_conversion::Run(x));std::cout<<' '<<narrow(x)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, x := range []int64{-1 << 63, -65536, -32769, -32768, -1, 0, 1, 255, 256, 32767, 32768, 65536, 1<<63 - 1} {
		values := integerConversionExpected(uint64(x), 3, 4)
		small := integerConversionExpected(uint64(x), 3, 1)
		bits, err := strconv.ParseUint(small[2], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, collectionToken(strings.Join(values[:3], "|")).token, int64(bits))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
