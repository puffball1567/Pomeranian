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

func testLazyOwnerTemporaryLibrary(t *testing.T) {
	files := lazyOwnerTemporaryFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Evaluate", "export function Evaluate", 1)
	files["library.kirsrc"] = `import {Evaluate} from "./main.kirsrc";import {Read,Take} from "./owners.kirsrc";export function Run(seed:int64):string{return Evaluate(seed);}export c function temporaryValue(seed:int64):int64{const n=seed%1000;return n<0?Read(box(n+40)):Take(box(n+42));}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "lazy_temporary"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "lazy_temporary")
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
static void WriteText(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){WriteText(lazy_temporary::Run(seed));std::cout<<' '<<temporaryValue(seed)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		n := seed % 1000
		value := n + 42
		if n < 0 {
			value = n + 40
		}
		fmt.Fprintln(&want, collectionToken(handwrittenLazyOwnerTemporaries(seed)).token, value)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d public C++/C ABI client inputs with private temporary owners", len(rows))
}
