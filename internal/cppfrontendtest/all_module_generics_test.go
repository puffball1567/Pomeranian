package cppfrontendtest

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendModuleGenerics(t *testing.T) {
	if !t.Run("Transport", testModuleGenericTransport) || !t.Run("Rejections", testModuleGenericRejections) {
		return
	}
	ok := true
	for _, direct := range []bool{true, false} {
		ok = t.Run(fmt.Sprintf("MatrixDirect%t", direct), func(t *testing.T) {
			checkGenericDefaultsMatrix(t, standardTextModule(t, moduleGenericFiles(direct), "main.kirsrc", sourcecompiler.Options{}))
		}) && ok
	}
	ok = t.Run("Library", testModuleGenericLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testModuleGenericCompilerMemory)
	}
}

func testModuleGenericTransport(t *testing.T) {
	for _, direct := range []bool{true, false} {
		m := standardTextModule(t, moduleGenericFiles(direct), "main.kirsrc", sourcecompiler.Options{})
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := kir.Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable module generic transport", err)
		}
		functions := map[string]kir.Function{}
		for _, f := range m.Functions {
			functions[f.Name] = f
		}
		for _, name := range moduleGenericNames {
			count := 0
			for _, f := range m.Functions {
				if strings.HasSuffix(f.Name, "_"+name) && !strings.HasPrefix(f.Name, "$default_") {
					count++
					if len(f.TypeParameters) == 0 {
						t.Fatal("generic source export lost parameters", f.Name)
					}
				}
			}
			if count != 1 {
				t.Fatal("source aliases duplicated/lost a generic definition", name, count)
			}
		}
		adapters := 0
		for _, f := range m.Functions {
			if !strings.HasPrefix(f.Name, "$default_") {
				continue
			}
			name := strings.TrimPrefix(f.Name, "$default_")
			name = name[:strings.LastIndex(name, "_")]
			base, found := functions[name]
			if !found || !reflect.DeepEqual(f.TypeParameters, base.TypeParameters) {
				t.Fatal("module adapter lost generic contract", f.Name)
			}
			adapters++
		}
		if adapters == 0 || len(m.Exports) != 0 {
			t.Fatal("source templates require private adapters and no implicit native exports", adapters, m.Exports)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	moduleGenericLibrary(t)
	testModuleGenericRejections(t)
}
