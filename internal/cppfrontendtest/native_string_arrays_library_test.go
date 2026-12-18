package cppfrontendtest

import (
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeStringArraysLibrary(t *testing.T) {
	source := `import cpp {CreateMove,Rvalue,Read,ReplaceMove,Finish} from "strings";
 export function RoundTrip(input:[2]string):[2]string{let owner=CreateMove(input);const saved=Rvalue(owner);assert(Read(owner)==input);ReplaceMove(owner,["changed",""]);Finish(owner);return saved;}
 export c function marker(n:uint64):uint64{const saved=RoundTrip(["first","second"]);assert(saved[0]=="first");return n+7;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeStringArrayCatalog(t), Library: "string_array_api"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "string_array_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{artifact.Header, cabi} {
		for _, private := range []string{"string_arrays::", "kir_native_owner", "api.hpp"} {
			if strings.Contains(string(h), private) {
				t.Fatal("private native dependency escaped public header", private)
			}
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
` + nativeStringValueCodecCPP + `int main(){std::string tx,ty;std::uint64_t n;while(std::cin>>tx>>ty>>n){const auto out=string_array_api::RoundTrip({input_text(tx),input_text(ty)});for(const auto& text:out)output_text(text);std::cout<<marker(n)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(artifact.Source), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir, "-I" + nativeStringArrayDirectory}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for i, pair := range nativeStringInputs() {
		x, y := "h"+hex.EncodeToString([]byte(pair[0])), "h"+hex.EncodeToString([]byte(pair[1]))
		fmt.Fprintln(&input, x, y, i)
		fmt.Fprintln(&want, x, y, i+7)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-I"+nativeStringArrayDirectory)
}
