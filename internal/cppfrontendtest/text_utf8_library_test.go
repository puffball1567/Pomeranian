package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCPPFrontendTextUTF8Library(t *testing.T) {
	source := `import {encodeUtf8,decodeUtf8} from "std/text";
export function Run(i:int64):string{const raw=formatInteger(i)+"\0🐱";const d=decodeUtf8(raw);const round=encodeUtf8(d.value);const points:Array<uint32>=[uint32(i)];const encoded=encodeUtf8(points);return (d.ok&&round.ok&&raw.isValidUtf8()?"1":"0")+"|"+round.value+"|"+(encoded.ok?"1":"0")+"|"+encoded.value+"|"+formatInteger(raw.countUtf8CodePoints().value);}
export c function runC(i:int64):int64{return Run(i).length;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "text_utf8"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "text_utf8")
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
#include <string_view>
static void WriteText(const std::string& value){constexpr std::string_view hex="0123456789abcdef";std::cout<<'h';for(unsigned char c:value)std::cout<<hex.at(c>>4)<<hex.at(c&15);}
int main(){std::int64_t n=0;while(std::cin>>n){WriteText(text_utf8::Run(n));std::cout<<' '<<runC(n)<<'\n';}}
// @spatial
// @initcheck
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": enumMapKeyChecked(artifact.Source), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, i := range []int64{-1 << 63, -255, -4, -3, -2, -1, 0, 1, 2, 3, 4, 255, 1<<63 - 1} {
		raw := fmt.Sprint(i) + "\x00🐱"
		ok, encoded := goUTF8Encode([]uint32{uint32(i)})
		flag := "0"
		if ok {
			flag = "1"
		}
		result := "1|" + raw + "|" + flag + "|" + encoded + "|" + fmt.Sprint(utf8.RuneCountInString(raw))
		fmt.Fprintln(&input, i)
		fmt.Fprint(&want, collectionToken(result).token, " ", len(result), "\n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
