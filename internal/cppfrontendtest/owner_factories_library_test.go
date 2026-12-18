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

func testOwnerFactoryLibrary(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			files := ownerFactoryFiles()
			files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateOwnerFactories", "export function EvaluateOwnerFactories", 1)
			files["library.kirsrc"] = `import {EvaluateOwnerFactories} from "./main.kirsrc";import {Observe,FromBox} from "./factories.kirsrc";export function Run(seed:int64):string{return EvaluateOwnerFactories(seed);}export c function observed(seed:int64):int64{let p=box(seed%1000);return Observe(p,boxReadChecked(FromBox(p,25,3)).value);}`
			m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "owner_factories", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
			artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "owner_factories")
			if err != nil {
				t.Fatal(err)
			}
			cabi, err := kir.EmitCABIHeader(m)
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range [][]byte{artifact.Header, cabi} {
				if strings.Contains(string(h), "kir_box") || strings.Contains(string(h), "native_owner") {
					t.Fatal("private owner leaked through ABI")
				}
			}
			client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "native_counter.hpp"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(owner_factories::Run(seed));std::cout<<' '<<observed(seed)<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}
// @koichiro
`
			dir := t.TempDir()
			for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir, "-Itestdata"}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				extra := int64(0)
				if capacity > 0 {
					extra = seed%1000 + 3
				}
				fmt.Fprintln(&input, seed)
				fmt.Fprintln(&want, collectionToken(handwrittenOwnerFactories(seed, capacity)).token, seed%1000+extra, 0, 1, 1)
			}
			checkNativeLibraryClient(t, dir, input.String(), want.String(), "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: separate C++/C ABI clients and exactly one created/released native resource per run", len(lazyOwnerInputs()), capacity)
		})
	}
}
