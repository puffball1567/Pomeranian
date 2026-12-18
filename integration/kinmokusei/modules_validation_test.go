package kirbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
)

func writeModuleSources(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, code := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "main.km")
}

func TestBridgeModuleBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, main, dependency, want string }{
		{"missing name", `import { missing } from "./dep";function result():int64{return 0;}`, `function visible():int64{return 1;}`, "frontend:"},
		{"unimported name", `import { visible } from "./dep";function result():int64{return hidden();}`, `function visible():int64{return 1;}function hidden():int64{return 2;}`, "frontend:"},
		{"binding collision", `import { visible } from "./dep";function visible():int64{return 0;}function result():int64{return visible();}`, `function visible():int64{return 1;}`, "frontend:"},
		{"duplicate binding", `import { visible } from "./dep";import { visible } from "./dep";function result():int64{return visible();}`, `function visible():int64{return 1;}`, "frontend:"},
		{"import cycle", `import { visible } from "./dep";function result():int64{return visible();}`, `import { result } from "./main";function visible():int64{return result();}`, "frontend:"},
		{"dependency entry", `import { visible } from "./dep";function run():int64{return visible();}`, `function visible():int64{return 1;}function result():int64{return 99;}`, "root modules"},
		{"dependency global", `import { visible } from "./dep";function result():int64{return visible();}`, `let state:int64=1;function visible():int64{return state;}`, "top-level scalar functions"},
		{"dependency capture", `import { visible } from "./dep";function result():int64{return visible(1)();}`, `function visible(x:int64):()=>int64{return ():int64=>x;}`, "unresolved value identity"},
		{"source export private", `import { hidden } from "./dep";function result():int64{return hidden();}`, `export function visible():int64{return hidden();}function hidden():int64{return 1;}`, "does not export"},
		{"C ABI export distinct", `import { visible } from "./dep";function result():int64{return visible();}`, `export c("api_visible") function visible():int64{return 1;}`, "C ABI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "C ABI export distinct" {
				t.Skip("source C ABI exports are lowered by the bridge")
			}
			path := writeModuleSources(t, map[string]string{"main.km": tc.main, "dep.km": tc.dependency})
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no module: %v", tc.want, err)
			}
		})
	}
	path := writeModuleSources(t, map[string]string{
		"main.km": `import { middle } from "./dep";function result():int64{return base();}`,
		"dep.km":  `import { base } from "./base";function middle():int64{return base();}`,
		"base.km": `function base():int64{return 1;}`,
	})
	if _, err := CheckAndLower([]string{path}, "result"); err == nil || !strings.Contains(err.Error(), "frontend:") {
		t.Fatal("transitive name leaked", err)
	}
	path = writeModuleSources(t, map[string]string{"main.km": `import { absent } from "./missing";function result():int64{return 0;}`})
	if _, err := CheckAndLower([]string{path}, "result"); err == nil {
		t.Fatal("missing file accepted")
	}
}

func TestBridgeModuleRelocationAndReuse(t *testing.T) {
	checked, err := compiler.CheckFiles([]string{"testdata/modules/main.km"})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	before, err := json.Marshal(checked.Program)
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	for run := 0; run < 2; run++ {
		m, err := lower(checked.Program, "result")
		if err != nil {
			t.Fatal(err)
		}
		encoded, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if run == 0 {
			want = encoded
		} else if !bytes.Equal(want, encoded) {
			t.Fatal("repeated lowering changed module")
		}
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("module lowering mutated checked AST")
		}
		// Nine Id types (eight integer widths and bool), one Map and one
		// Clamp. Diamond imports must share the Id<int64> instance.
		instances := 0
		for _, f := range m.Functions {
			if strings.HasPrefix(f.Name, "kir_generic_") {
				instances++
			}
		}
		if instances != 11 {
			t.Fatalf("want 11 shared concrete instances, got %d", instances)
		}
	}
	files := map[string]string{}
	for _, name := range []string{"main", "types", "shared", "left", "right"} {
		data, err := os.ReadFile("testdata/modules/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = "\n// relocation probe\n" + string(data)
	}
	path := writeModuleSources(t, files)
	m, err := CheckAndLower([]string{path}, "result")
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(want, got) {
		t.Fatal("module graph changed under relocation", err)
	}
	for _, imp := range checked.Program.Imports {
		bad := imp
		bad.ResolvedPath = ""
		if checkLinkedImports(&ast.Program{Imports: []ast.ImportDecl{bad}}) == nil {
			t.Fatal("unchecked target accepted")
		}
		bad = imp
		bad.NameSpans = nil
		if checkLinkedImports(&ast.Program{Imports: []ast.ImportDecl{bad}}) == nil {
			t.Fatal("unchecked names accepted")
		}
	}
}
