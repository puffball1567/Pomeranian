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

func testSavedRestFunctionLibrary(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `function Seed():int64{return 3;}function Sum(head:int64=Seed(),...xs:Array<int64>):int64{let sum=head;for(const n of xs){sum+=n;}return sum;}export default Sum;`,
		"api.kirsrc":  `export {default} from "./core.kirsrc";`,
		"main.kirsrc": `import Sum from "./api.kirsrc";function Seed():int64{return 99;}class Utility{static Sum(head:int64,...xs:Array<int64>):int64{let sum=head;for(const n of xs){sum+=n;}return sum;}}export function Run(v:int64):int64{const f=Sum;const g=f;g?.();return (g)(v,1,...[2,3]);}export c function runC(v:int64):int64{const f=Utility.Sum;return f(v,3);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "saved_rest_functions"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "saved_rest_functions")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Sum", "Seed", "Utility", "$module"} {
			if strings.Contains(string(h), name) {
				t.Fatal("private callable leaked", name)
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<saved_rest_functions::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n+6, n+3)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
