package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorSwitchEffectsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/constructor-switch-effects/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendConstructorSwitchEffectsLibrary(t *testing.T) {
	files := map[string]string{"math.kirsrc": `export function Next(v:uint64):uint64{return v+1;}`, "main.kirsrc": `import * as Math from "./math.kirsrc";class A{value:uint64;constructor(n:uint64){if(n%uint64(2)==uint64(0)){let total=n;switch(n%uint64(3)){case uint64(0):total+=2;break;default:total+=4;}this.value=Math.Next(total);}else{let total=n;for(let i=0;i<2;i++){switch(i){case 0:total+=5;continue;default:total+=7;}total+=11;}this.value=Math.Next(total);}}}export function Run(n:uint64):uint64{return new A(n).value;}export c function adjusted(n:uint64):uint64{return Run(n);}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "constructor_switch_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "constructor_switch_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	const client = `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n){std::cout<<constructor_switch_api::Run(n)<<' '<<adjusted(n)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		extra := uint64(24)
		if n%2 == 0 {
			extra = 5
			if n%3 == 0 {
				extra = 3
			}
		}
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n+extra, n+extra)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d values match Go across source helpers and separate C++/scalar C ABI clients", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}
