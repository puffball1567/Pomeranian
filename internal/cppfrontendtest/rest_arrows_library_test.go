package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendRestArrowsLibrary(t *testing.T) {
	const source = `const Sum=<T extends integer>(...values:Array<T>):T=>{let sum:T=T(0);for(const value of values){sum+=value;}return sum;};export function Add(x:uint64,y:uint64):uint64{const sum=Sum<uint64>;return sum(x,y);}export c function addWords(x:uint64,y:uint64):uint64{return Sum(x,y);}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "rest_arrows"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "rest_arrows")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, c} {
		for _, bad := range []string{"vector", "Sum", "template"} {
			if strings.Contains(string(h), bad) {
				t.Fatal("private rest interface escaped public header", bad)
			}
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y)std::cout<<rest_arrows::Add(x,y)<<' '<<addWords(x,y)<<'\n';}
// @koichiro
// @spatial
// @initcheck
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x, v.y)
		sum := v.x + v.y
		fmt.Fprintln(&want, sum, sum)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String())
}
