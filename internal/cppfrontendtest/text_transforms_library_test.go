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

func testTextTransformLibrary(t *testing.T) {
	source := `function Text(v:int64):string{const text=("PREFIX:"+formatInteger(v)+":Az\0\xff:TAIL").stripPrefix("PREFIX:").stripSuffix(":TAIL");
const first=text.cut(":");const last=text.cutLast(":");return first.before+"|"+last.after.toLowerAscii()+"|"+text.toUpperAscii();}
export function Run(v:int64):string{return Text(v);}
export c function runC(v:int64):int64{return len(Text(v));}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "text_transforms"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "text_transforms")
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
int main(){std::int64_t n;while(std::cin>>n){WriteText(text_transforms::Run(n));std::cout<<' '<<runC(n)<<" \n";}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 2, 3, 4, 31, 255, 1<<63 - 1} {
		fmt.Fprintln(&input, n)
		text := fmt.Sprint(n, ":Az\x00\xff")
		before, _, _ := strings.Cut(text, ":")
		last := text[strings.LastIndex(text, ":")+1:]
		result := before + "|" + handwrittenAsciiCase(last, false) + "|" + handwrittenAsciiCase(text, true)
		fmt.Fprint(&want, collectionToken(result).token, " ", collectionToken(int64(len(result))).token, " \n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
