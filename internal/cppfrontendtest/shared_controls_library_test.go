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

func testSharedControlLibrary(t *testing.T) {
	files := sharedControlFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateSharedControl", "export function EvaluateSharedControl", 1)
	files["library.kirsrc"] = `import {EvaluateSharedControl} from "./main.kirsrc";export function Run(seed:int64):string{return EvaluateSharedControl(seed);}export c function observed(seed:int64):int64{let p=sharedBox(seed%1000);const w=weakBox(p);let seen=0;for(let i=0;i<3;i++){const alias=p;p=null;seen+=sharedRead(alias).value;if(i<2){p=alias;continue;}}return seen+(weakRead(w).ok?1:0);}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "shared_controls"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "shared_controls")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "shared_ptr") || strings.Contains(string(artifact.Header), "weak_ptr") {
		t.Fatal("private owners/views exposed")
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){Text(shared_controls::Run(seed));std::cout<<' '<<observed(seed)<<'\n';}}
// @koichiro
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		value := 3 * (seed % 1000)
		fmt.Fprintln(&want, collectionToken(handwrittenSharedControl(seed)).token, value)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs: separate C++ string/scalar C ABI clients with private shared/weak control lifetimes", len(rows))
}
