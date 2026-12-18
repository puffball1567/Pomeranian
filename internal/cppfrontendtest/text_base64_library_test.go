package cppfrontendtest

import (
	"encoding/base64"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testTextBase64Library(t *testing.T) {
	source := `import {encodeBase64} from "std/text";
export function Run(i:int64):string{const raw=formatInteger(i)+"\0\xff";const e=encodeBase64(raw);const ue=raw.encodeBase64Url();const d=e.value.decodeBase64();const ud=ue.value.decodeBase64Url();return (e.ok&&ue.ok&&d.ok&&ud.ok?"1":"0")+"|"+e.value+"|"+ue.value+"|"+d.value+"|"+ud.value;}
export c function runC(i:int64):int64{return Run(i).length;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "text_base64"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "text_base64")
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
int main(){std::int64_t n;while(std::cin>>n){WriteText(text_base64::Run(n));std::cout<<' '<<runC(n)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, i := range []int64{-1 << 63, -255, -4, -3, -2, -1, 0, 1, 2, 3, 4, 255, 1<<63 - 1} {
		raw := fmt.Sprint(i) + "\x00\xff"
		e := base64.StdEncoding.EncodeToString([]byte(raw))
		ue := base64.RawURLEncoding.EncodeToString([]byte(raw))
		result := "1|" + e + "|" + ue + "|" + raw + "|" + raw
		fmt.Fprintln(&input, i)
		fmt.Fprint(&want, collectionToken(result).token, " ", len(result), "\n")
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
