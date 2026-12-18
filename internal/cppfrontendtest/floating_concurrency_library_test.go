package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testFloatingConcurrencyLibrary(t *testing.T) {
	files := floatingConcurrencyFiles()
	files["main.kirsrc"] = strings.ReplaceAll(files["main.kirsrc"], "function Wide", "export function Wide")
	files["main.kirsrc"] = strings.ReplaceAll(files["main.kirsrc"], "function Narrow", "export function Narrow")
	files["library.kirsrc"] = `import {Wide,Narrow} from "./main.kirsrc";
 function Echo64(v:float64):float64{return v;}function Echo32(v:float32):float32{return v;}
 export function WideRun(a:uint64,b:uint64,n:int64,flag:boolean):[30]uint64{return Wide(a,b,n,flag);}
 export function NarrowRun(a:uint32,b:uint32,n:int64,flag:boolean):[30]uint64{return Narrow(a,b,n,flag);}
 export c function round64(bits:uint64):uint64{const job=startTask(Echo64,bitCast<float64>(bits));return bitCast<uint64>(taskJoin(job).value);}
 export c function round32(bits:uint32):uint64{const job=startTask(Echo32,bitCast<float32>(bits));return uint64(bitCast<uint32>(taskJoin(job).value));}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "floating_concurrency"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "floating_concurrency")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, cabi} {
		for _, private := range []string{"shared_future", "kir_channel_state"} {
			if strings.Contains(string(h), private) {
				t.Fatal("private concurrent state in public header")
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t x,y;std::int64_t n;bool flag;while(std::cin>>a>>b>>x>>y>>n>>flag){for(auto v:floating_concurrency::WideRun(a,b,n,flag)){std::cout<<v<<' ';}for(auto v:floating_concurrency::NarrowRun(x,y,n,flag)){std::cout<<v<<' ';}std::cout<<round64(a)<<' '<<round32(x)<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-pthread"}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := floatingConcurrencyVectors(true)
	checkNativeLibraryClient(t, d, input, want, "-pthread")
}
