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

func TestCPPFrontendClassDiscoveryLibrary(t *testing.T) {
	catalog := classDiscoveryCatalog(t)
	source := strings.Replace(classDiscoverySource, "function Evaluate", "export function Evaluate", 1) + `export c function ClassTotal(x:uint64,y:uint64):uint64{return Evaluate(x,y)[1];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir", Library: "class_values"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "class_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "kir_native_owner") {
		t.Fatal("private native owner escaped public header")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){if(ClassTotal(x,y)!=x+y)return 1;
 for(auto v:class_values::Evaluate(x,y))std::cout<<v<<' ';std::cout<<0<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := classDiscoveryVectors()
	checkNativeLibraryClient(t, d, input, want, "-Itestdata")
}
