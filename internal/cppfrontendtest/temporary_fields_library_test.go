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

func testTemporaryFieldLibrary(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			files := temporaryFieldFiles()
			files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateTemporaryFields", "export function EvaluateTemporaryFields", 1)
			files["library.kirsrc"] = `import {EvaluateTemporaryFields} from "./main.kirsrc";import {Borrow,Fresh} from "./fields.kirsrc";export function Run(seed:int64):string{return EvaluateTemporaryFields(seed);}export c function observed(seed:int64):int64{return Borrow(Fresh(51,seed%1000).owner,52,3);}`
			m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "temporary_fields", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
			artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "temporary_fields")
			if err != nil {
				t.Fatal(err)
			}
			cabi, err := kir.EmitCABIHeader(m)
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range [][]byte{artifact.Header, cabi} {
				if strings.Contains(string(h), "kir_box") || strings.Contains(string(h), "native_owner") {
					t.Fatal("private owner exposed in library interface")
				}
			}
			client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "native_counter.hpp"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(temporary_fields::Run(seed));std::cout<<' '<<observed(seed)<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}
// @koichiro
`
			dir := t.TempDir()
			for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir, "-Itestdata"}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
			input, want := temporaryFieldLibraryVectors(capacity)
			checkNativeLibraryClient(t, dir, input, want, "-Itestdata")
		})
	}
}

func temporaryFieldLibraryVectors(capacity uint32) (string, string) {
	var input, want strings.Builder
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, collectionToken(handwrittenTemporaryFields(seed, capacity)).token, seed%1000+3, 0, 1, 1)
	}
	return input.String(), want.String()
}
