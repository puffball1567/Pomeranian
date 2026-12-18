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

func TestCPPFrontendNativeStringValueLibrary(t *testing.T) {
	source := `import cpp {Create,ReadText,WriteValue,FreeTake} from "text";export function RoundTrip(input:string):string{let value=Create(input);const saved=ReadText(value);WriteValue(value,"changed");FreeTake(value);return saved;}export c function marker(n:uint64):uint64{const text=RoundTrip("fixed");if(text=="fixed"){return n+7;}return n;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeStringValueCatalog(t), Library: "native_text_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "native_text_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, cabi} {
		if strings.Contains(string(h), "native_strings::Text") || strings.Contains(string(h), "kir_native_owner") {
			t.Fatal("private native storage escaped public header")
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
` + nativeStringValueCodecCPP + `int main(){std::string tx;std::uint64_t n;while(std::cin>>tx>>n){output_text(native_text_api::RoundTrip(input_text(tx)));std::cout<<marker(n)<<'\n';}}`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-I" + nativeStringValueDirectory}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for i, p := range nativeStringInputs() {
		token := "h" + hex.EncodeToString([]byte(p[0]))
		fmt.Fprintln(&input, token, i)
		fmt.Fprintln(&want, token, i+7)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-I"+nativeStringValueDirectory)
}
