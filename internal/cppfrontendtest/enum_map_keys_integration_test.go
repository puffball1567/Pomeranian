package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func enumMapKeyChecked(cpp []byte) []byte {
	return append(cpp, []byte("\n// @koichiro\n// @spatial\n// @initcheck\n")...)
}

func TestCPPFrontendEnumMapKeysCLI(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("../../examples/native-enum-map-keys/modes.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "modes.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var output, diagnostic bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", "../../examples/native-enum-map-keys", "-frontend", buildFrontend(t), "-executable", "../../examples/native-enum-map-keys/main.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(output.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-I../../examples/native-enum-map-keys")
}

func TestCPPFrontendEnumMapKeysNativePolicy(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("testdata/native_enum_key_policy.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "policy.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	source := `type E=CppEnum<"native_enum_key_policy.hpp","key_policy_fixture::Key",uint16>;function result():int64{const a=enumFromValue<E>(uint16(1));const b=enumFromValue<E>(uint16(65535));const zero=enumFromValue<E>(uint16(0));let m=new Map<E,string>();m=mapSet(m,a,"answer");m=mapSet(m,b,"other");const frozen=m;m=mapSet(m,a,"changed");const keys=toSorted(mapKeys(frozen));if(len(m)!=2||mapGet(frozen,a).value!="answer"||mapGet(m,b).value!="other"||mapHas(m,zero)){return -1;}if(enumValue(arrayRead(keys,1).value)!=uint16(65535)){return -2;}return 42;}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Executable: true}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(b), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendEnumMapKeysTypeOnly(t *testing.T) {
	discoverEnumCatalog(t)
	for _, typ := range []string{`Map<E,boolean>`, `Array<Map<E,boolean>>`, `Map<string,Map<E,boolean>>`, `(m:Map<E,boolean>)=>Map<E,boolean>`} {
		t.Run(typ, func(t *testing.T) {
			files := map[string]string{"types.kirsrc": `type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export type Table=` + typ + `;`, "main.kirsrc": `import type {Table} from "./types.kirsrc";function Unused(v:Table):Table{return v;}function result():int64{return 42;}`}
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			b, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(b), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}

func TestCPPFrontendEnumMapKeysLibrary(t *testing.T) {
	discoverEnumCatalog(t)
	source := `type E=CppEnum<"native_enums.hpp","enum_fixture::U16",uint16>;
function Score(x:uint16,y:uint16):[6]uint64{const a=enumFromValue<E>(x);const b=enumFromValue<E>(y);const m=mapSet(mapSet(new Map<E,uint64>(),a,uint64(11)),b,uint64(22));const keys=toSorted(mapKeys(m));return [uint64(len(m)),mapGet(m,a).value,mapGet(m,b).value,uint64(enumValue(arrayRead(keys,0).value)),uint64(enumValue(arrayRead(keys,keys.length-1).value)),uint64(len(mapDelete(m,a)))];}
export function Evaluate(x:uint16,y:uint16):[6]uint64{return Score(x,y);}export c function keyCount(x:uint16,y:uint16):uint64{return Score(x,y)[0];}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "enum_keys"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "enum_keys")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"enum_fixture", "unordered_map", "kir_enum_map_hash", "kir_enum_map_equal"} {
		if strings.Contains(string(a.Header), forbidden) || strings.Contains(string(c), forbidden) {
			t.Fatal("private enum map policy leaked", forbidden)
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto a=static_cast<std::uint16_t>(x),b=static_cast<std::uint16_t>(y);std::cout<<keyCount(a,b)<<' ';for(auto v:enum_keys::Evaluate(a,b))std::cout<<v<<' ';std::cout<<'\n';}}
// @koichiro
// @spatial
// @initcheck
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(append([]byte("// @koichiro\n"), a.Source...)), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		x, y := uint16(v.x), uint16(v.y)
		n, atA := uint64(2), uint64(11)
		if x == y {
			n, atA = 1, 22
		}
		lo, hi := x, y
		if lo > hi {
			lo, hi = hi, lo
		}
		fmt.Fprintln(&input, v.x, v.y)
		fmt.Fprintf(&want, "%d %d %d %d %d %d %d \n", n, n, atA, 22, lo, hi, n-1)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-Itestdata")
}

func TestCPPFrontendEnumMapKeysGuards(t *testing.T) {
	discoverEnumCatalog(t)
	for _, probe := range []struct {
		symbol, base string
		reject       bool
	}{{"U8", "uint8", false}, {"U8", "uint16", true}, {"Plain", "uint32", true}, {"Custom", "uint8", true}} {
		t.Run(probe.symbol+probe.base, func(t *testing.T) {
			source := `type E=CppEnum<"native_enums.hpp","enum_fixture::` + probe.symbol + `",` + probe.base + `>;type Table=Map<E,boolean>;function Unused(v:Table):Table{return v;}function result():int64{return 42;}`
			b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(t.TempDir(), "guards.cpp")
			if err = os.WriteFile(p, b, 0600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("clang++", "-std=c++20", "-fsyntax-only", "-Itestdata", p).CombinedOutput()
			if probe.reject {
				if err == nil || !strings.Contains(string(out), "native enum") {
					t.Fatal("key-only enum guard missing", err, string(out))
				}
			} else if err != nil {
				t.Fatal(err, string(out))
			}
		})
	}
}
