package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendModuleExtensions(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testModuleExtensionInputs)
	values := t.Run("Values", testModuleExtensionValues)
	effects := t.Run("Effects", testModuleExtensionEffects)
	if !inputs || !values || !effects {
		return
	}
	if !t.Run("Library", testModuleExtensionLibrary) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := moduleExtensionCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d extension module graphs", len(cases))
	})
}

func testModuleExtensionValues(t *testing.T) {
	for _, lists := range []bool{false, true} {
		t.Run(fmt.Sprint(lists), func(t *testing.T) {
			dir := writeSourceModules(t, moduleExtensionFiles(lists))
			data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())}, nil)
			if err != nil {
				t.Fatal(err)
			}
			m, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			canonical, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = kir.Decode(canonical)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(m)
			if err != nil || !bytes.Equal(canonical, again) {
				t.Fatal("unstable module extension transport", err)
			}
			for _, marker := range []string{"method_lookup", "member-call", "checked-value", "argument-spread", "bound-capture", "local-function-ref"} {
				if bytes.Contains(canonical, []byte(marker)) {
					t.Fatal("private module extension staging escaped", marker)
				}
			}
			echoes := 0
			for _, f := range m.Functions {
				if strings.HasSuffix(f.Name, "_Echo") && len(f.TypeParameters) > 0 {
					echoes++
				}
			}
			if echoes != 2 {
				t.Fatal("extension declarations cloned across aliases/star diamond", echoes)
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbols := map[string]string{}
			for _, f := range m.Functions {
				symbols[f.Name] = f.Symbol
			}
			var harness, input, want strings.Builder
			harness.WriteString("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
			for _, f := range collectionFixtures() {
				if symbols["Run"+f.name] == "" {
					t.Fatal("missing run function", f.name)
				}
				fmt.Fprintf(&harness, "%s(x,y);", symbols["Run"+f.name])
			}
			fmt.Fprintf(&harness, "%s(x,y);std::cout<<'\\n';}}", symbols["Extra"])
			rows := nestedStorageInputs()
			for _, row := range rows {
				fmt.Fprintln(&input, row[0], row[1])
				for _, f := range collectionFixtures() {
					values := moduleExtensionObserved(f.values(row[0])[0], f.values(row[1])[0], row[0])
					if len(values) != 33 {
						t.Fatal("unexpected observation count", len(values))
					}
					for _, v := range values {
						fmt.Fprint(&want, v.token, " ")
					}
				}
				for _, v := range []uint64{row[0] + 102, row[0] + 2, row[0], row[0] + 7, row[0] + 1, row[0] + 7, row[0] + 102} {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
			include, err := filepath.Abs("testdata")
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+include)
			t.Logf("%d pairs × twelve families × 33 complete observations plus seven overload results match handwritten Go", len(rows))
		})
	}
}
