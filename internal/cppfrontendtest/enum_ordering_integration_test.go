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

func TestCPPFrontendEnumOrderingCLI(t *testing.T) {
	d := t.TempDir()
	b, err := os.ReadFile("../../examples/native-enum-ordering/modes.hpp")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "modes.cpp")
	if err = os.WriteFile(p, []byte(strings.ReplaceAll(string(b), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, p)
	var output, diagnostic bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", "../../examples/native-enum-ordering", "-frontend", buildFrontend(t), "-executable", "../../examples/native-enum-ordering/main.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-I../../examples/native-enum-ordering")
}

func TestCPPFrontendEnumOrderingLibrary(t *testing.T) {
	discoverEnumCatalog(t)
	files := map[string]string{"main.kirsrc": `type E=CppEnum<"native_enums.hpp","enum_fixture::U16",uint16>;import {clamp} from "std/numeric";
function Limit(x:uint16,y:uint16):uint16{return enumValue(clamp(enumFromValue<E>(x),enumFromValue<E>(y),enumFromValue<E>(uint16(0))));}
export function Bound(x:uint16,y:uint16):uint16{return Limit(x,y);}
export c function boundC(x:uint16,y:uint16):uint16{return Limit(x,y);}
export function Order(x:uint16):[3]uint64{const value=enumFromValue<E>(x);const zero=enumFromValue<E>(uint16(0));const rows=[{key:value,id:uint64(0)},{key:zero,id:uint64(1)},{key:value,id:uint64(2)}];const sorted=toSortedBy(rows,(r:{key:E,id:uint64}):E=>r.key);return [sorted[0].id,sorted[1].id,sorted[2].id];}`}
	d := writeSourceModules(t, files)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "kir", Library: "enum_ordering"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "enum_ordering")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "enum_fixture") || strings.Contains(string(c), "enum_fixture") {
		t.Fatal("native enum identity escaped public headers")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto a=static_cast<std::uint16_t>(x),b=static_cast<std::uint16_t>(y);std::cout<<enum_ordering::Bound(a,b)<<' '<<boundC(a,b)<<' ';for(auto id:enum_ordering::Order(a))std::cout<<id<<' ';std::cout<<'\n';}}
// @koichiro
// @spatial
// @initcheck
`
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n// @spatial\n// @initcheck\n")...), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata", "-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, row := range taskDataInputs() {
		x, y := uint16(row.x), uint16(row.y)
		v := x
		if v > y {
			v = y
		}
		ids := []int{1, 0, 2}
		if x == 0 {
			ids = []int{0, 1, 2}
		}
		fmt.Fprintln(&input, row.x, row.y)
		fmt.Fprintf(&want, "%d %d %d %d %d \n", v, v, ids[0], ids[1], ids[2])
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-Itestdata")
}
