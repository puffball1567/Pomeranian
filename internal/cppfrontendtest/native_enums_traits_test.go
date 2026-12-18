package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeEnumsTraits(t *testing.T) {
	nativeEnumCatalog(t)
	for _, c := range []struct {
		name, symbol, underlying string
		reject                   bool
	}{
		{"scoped", "enum_fixture::U8", "uint8", false},
		{"wrong-representation", "enum_fixture::U8", "uint16", true},
		{"unscoped", "enum_fixture::Plain", "uint32", true},
		{"custom-comparison", "enum_fixture::Custom", "uint8", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			source := `type E=CppEnum<"native_enums.hpp","` + c.symbol + `",` + c.underlying + `>;function Unused(value:E):E{return value;}function result():int64{return 42;}`
			b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, bytes.NewBufferString(source))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "traits.cpp")
			if err = os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			// Semantic inspection only: invalid representation guards are never linked or executed.
			out, err := exec.Command("clang++", "-std=c++20", "-fsyntax-only", "-Itestdata", path).CombinedOutput()
			if c.reject {
				if err == nil || !strings.Contains(string(out), "native enum") {
					t.Fatal("missing enum identity guard", err, string(out))
				}
			} else if err != nil {
				t.Fatal(err, string(out))
			}
		})
	}
}

func TestCPPFrontendNativeEnumsLaterHeader(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	b, err := os.ReadFile(catalog)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err = json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	doc["libraries"] = append(doc["libraries"].([]any), map[string]any{"name": "later", "functions": []any{map[string]any{"name": "Value", "parameters": []any{}, "result": "u64", "contract": map[string]any{"header": "native_enum_later.hpp", "symbol": "enum_later_value", "effects": "pure", "noThrow": true, "safety": "trusted", "trustReason": "Reviewed scalar fixture."}}}})
	b, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(catalog, b, 0600); err != nil {
		t.Fatal(err)
	}
	probe := filepath.Join(t.TempDir(), "later.cpp")
	if err = os.WriteFile(probe, []byte("// @koichiro\n#include \"native_enum_later.hpp\"\n// @koichiro\n"), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, probe)
	source := `import cpp {OneU8} from "enums";import cpp {Value} from "later";function result():int64{const value=OneU8();return value==value?int64(Value()):0;}`
	b, err = sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "cpp"}, bytes.NewBufferString(source))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "guards.cpp")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("clang++", "-std=c++20", "-fsyntax-only", "-Itestdata", path).CombinedOutput()
	if err == nil || !strings.Contains(string(out), "native enum comparison overloads require an explicit binding") {
		t.Fatal("late global comparison bypassed enum guard", err, string(out))
	}
}
