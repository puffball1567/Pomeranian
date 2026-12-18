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

func recordCompositionLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := recordCompositionFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}export function Get(n:int64):Native{return MakeNative(n);}export function Invoke(value:Native,n:int64):int64{return Evaluate(value,n);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "composed"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "composed")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"std::function", "virtual ", "CopyValue", "Types."} {
		if strings.Contains(string(a.Header), text) || strings.Contains(string(cabi), text) {
			t.Fatal("private composition leaked into native API", text)
		}
	}
	return a, cabi
}

func testRecordCompositionLibrary(t *testing.T) {
	a, cabi := recordCompositionLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
static std::int64_t Negative(std::int64_t n) noexcept{return -n;}
int main(){std::int64_t n;while(std::cin>>n){const auto m=n%31;auto value=composed::Get(n);const auto saved=value;value.run=&Negative;value.label="changed";std::cout<<composed::Run(n)<<' '<<runC(n)<<' '<<composed::Invoke(value,m)<<' '<<composed::Invoke(saved,m)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), a.Source...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		m := n % 31
		pair := int64(len("a\x00🐱") + len("tail-owned-012345678901234567890"))
		original := 2*m + 1 + int64(len("owned\x00🐱-012345678901234567890")) + pair
		score := original + int64(len("changed")+len("next"))
		changed := int64(len("changed")) + pair
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score, changed, original)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

const recordCompositionFreestandingSource = `type Base={x:int64};interface Extra{y:int64;}interface Full extends Base,Extra{}type Alias=(Base&Extra)&{};function Sum(value:Alias):int64{return value.x+value.y;}function result():int64{const value:Full={x:20,y:22};return Sum(value);}`

func recordCompositionFreestandingCPP(t *testing.T) []byte {
	t.Helper()
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 2}, strings.NewReader(recordCompositionFreestandingSource))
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
	return append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<"+m.Entry+"()<<'\\n';}\n")...)
}
func testRecordCompositionFreestanding(t *testing.T) {
	checkMapNativeModes(t, recordCompositionFreestandingCPP(t), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
