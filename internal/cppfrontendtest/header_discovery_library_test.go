package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendHeaderDiscoveryLibrary(t *testing.T) {
	catalog := discoverHeaderCatalog(t)
	source := strings.Replace(headerDiscoverySource, "function Evaluate", "export function Evaluate", 1) + `export c function DiscoveredMix(x:uint64,y:uint64):uint64{return Evaluate(x,y,0,0)[11];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir", Library: "discovered_values"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "discovered_values")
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
int main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){
 if(DiscoveredMix(x,y)!=((x^y)+std::uint64_t{17}))return 1;
 for(auto v:discovered_values::Evaluate(x,y,a,b))std::cout<<v<<' ';
 std::cout<<0<<'\n';}}
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), a.Source...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := headerDiscoveryVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}
