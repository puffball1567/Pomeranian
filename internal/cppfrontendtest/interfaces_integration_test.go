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

func TestCPPFrontendInterfacesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"providers.kirsrc": `interface Operation{run(x:int64):int64;}function Inc(x:int64):int64{return x+1;}function Twice(x:int64):int64{return x*2;}
export function create(flag:boolean):Operation{if(flag){return {run:Inc};}return {run:Twice};}`,
		"main.kirsrc": `import {create} from "./providers.kirsrc";interface Local{run(value:int64):int64;}
function Apply(v:Local,n:int64):int64{return v.run(n);}function result():int64{return Apply(create(true),5)+Apply(create(false),5);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "16\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendInterfacesLibrary(t *testing.T) {
	source := interfaceSource + `export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}
export function Create(flag:boolean):Calculator{return Choose(flag);}
export function Invoke(value:Calculator,n:int64):int64{return Apply(value,n);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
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
using Operation=sample::types::functions::Invoke::Parameter0;
static std::int64_t Neg(std::int64_t n) noexcept{return -n;}
int main(){std::int64_t n;while(std::cin>>n){
 Operation value=sample::Create(n<0);const auto saved=value;value.run=Neg;value.tag+=3;
 std::cout<<sample::Run(n)<<' '<<runC(n)<<' '<<sample::Invoke(value,n)<<' '<<sample::Invoke(saved,n)<<' '<<value.run(n)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []int64{-999, -101, -1, 0, 1, 101, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenInterfaces(seed)
		var original handwrittenCalculator = handwrittenSecondCalculator{}
		if seed < 0 {
			original = handwrittenFirstCalculator{}
		}
		fmt.Fprintln(&want, v, v, -seed+original.Tag()+3, original.Run(seed)+original.Tag(), -seed)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
