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

func testGenericRestModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"words.kirsrc": genericRestHelpers + `export function Words(values:Array<string>):Array<string>{return RestChanged("replacement-owned-012345678901234567890",...Forward(...values));}export function Count(...values:Array<string>):int64{return Matches("second",...values);}`,
		"main.kirsrc": `import {Words,Count} from "./words.kirsrc";
function result():int64{const original:Array<string> = ["first-owned-012345678901234567890","second"];const changed=Words(original);return len(original)*1000+len(changed)*100+Count(...changed)*10+len(arrayRead(original,0).value)+len(arrayRead(changed,0).value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	original := []string{"first-owned-012345678901234567890", "second"}
	changed := handwrittenGenericRest(original...)
	changed[0] = "replacement-owned-012345678901234567890"
	changed = append(changed, changed[0])
	want := len(original)*1000 + len(changed)*100 + int(handwrittenGenericCount(changed, "second"))*10 + len(original[0]) + len(changed[0])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

const genericRestLibrarySource = genericRestHelpers + `
function Score(n:int64):int64{const original:Array<string> = ["first-owned-012345678901234567890","second","third"];
const xs=slice(original,0,n);const ys=RestChanged("second",...Forward(...xs));
return len(original)*1000+len(ys)*100+Matches("second",...ys)*10+len(Gather<int64>())+len(Fixed("head"));}
export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`

func testGenericRestLibrary(t *testing.T) {
	data, diag, err := invokeLibrary(t, buildFrontend(t), genericRestLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "rest_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "template") {
			t.Fatal("private generic rest storage exposed in scalar API")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<rest_api::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for n := -2; n <= 5; n++ {
		original := []string{"first-owned-012345678901234567890", "second", "third"}
		values := handwrittenGenericRest(original[:collectionOffset(len(original), int64(n))]...)
		if len(values) != 0 {
			values[0] = "second"
		}
		values = append(values, "second")
		score := len(original)*1000 + len(values)*100 + int(handwrittenGenericCount(values, "second"))*10 + 1
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
