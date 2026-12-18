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

func testFloatingOwnerLibrary(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			files := floatingOwnerFiles()
			files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Mixed", "export function Mixed", 1)
			files["library.kirsrc"] = `import {Run64,Round64} from "./owners64.kirsrc";import {Run32,Round32} from "./owners32.kirsrc";import {Mixed} from "./main.kirsrc";
export function Wide(a:uint64,b:uint64,flag:boolean):[36]uint64{return Run64(a,b,flag);}
export function Narrow(a:uint32,b:uint32,flag:boolean):[36]uint64{return Run32(a,b,flag);}
export function Both(a:uint64,b:uint32):[4]uint64{return Mixed(a,b);}
export c function round64(bits:uint64):uint64{return Round64(bits);}
export c function round32(bits:uint32):uint64{return Round32(bits);}`
			m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "floating_owners", BoxSlots: &capacity})
			artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "floating_owners")
			if err != nil {
				t.Fatal(err)
			}
			cabi, err := kir.EmitCABIHeader(m)
			if err != nil {
				t.Fatal(err)
			}
			for _, header := range [][]byte{artifact.Header, cabi} {
				for _, private := range []string{"kir_owned_scalar", "kir_scalar_ref", "kir_bounded_box", "kir_shared", "kir_weak"} {
					if strings.Contains(string(header), private) {
						t.Fatal("private managed handle in public header", private)
					}
				}
			}
			client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t x,y;bool flag;while(std::cin>>a>>b>>x>>y>>flag){for(auto v:floating_owners::Wide(a,b,flag))std::cout<<v<<' ';for(auto v:floating_owners::Narrow(x,y,flag))std::cout<<v<<' ';for(auto v:floating_owners::Both(a,x))std::cout<<v<<' ';std::cout<<round64(a)<<' '<<round32(x)<<'\n';}}
// @koichiro
`
			dir := t.TempDir()
			for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
			input, want := floatingOwnerVectors(capacity, true)
			checkNativeLibraryClient(t, dir, input, want)
		})
	}
}
