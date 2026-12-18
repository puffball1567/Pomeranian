package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassStaticSetterCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/static-setters/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendClassStaticSetterLibrary(t *testing.T) {
	files := map[string]string{
		"math.kirsrc": `export function Next(v:uint64):uint64{return v+1;}`,
		"main.kirsrc": `import * as Math from "./math.kirsrc";namespace Helpers{namespace Scalar=Math;}class Sink{static set value(v:Box<uint64>){boxWrite(v,Helpers.Scalar.Next(boxRead(v)));}}export function Run(x:uint64):uint64{let v=box(x);Sink.value=v;return boxRead(v);}export c function next_value(x:uint64):uint64{return Run(x);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "static_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "static_api")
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
int main(){std::uint64_t x;while(std::cin>>x)std::cout<<static_api::Run(x)<<' '<<next_value(x)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x := uint64(p[0])
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, x+1, x+1)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d full values across imported source helpers, scoped namespace aliases and separate C++/scalar C ABI calls", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}

func TestCPPFrontendClassStaticSetterOwnershipRejections(t *testing.T) {
	source := `class Sink{static set value(v:Box<uint64>){const owned=v;}}function result():int64{const v=box(uint64(42));Sink.value=v;return int64(boxRead(v));}`
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(source))
	if err == nil || len(out) != 0 {
		t.Fatal("consumed setter argument remained usable", err)
	}
}
