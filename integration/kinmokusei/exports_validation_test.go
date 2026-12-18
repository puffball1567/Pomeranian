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
	"github.com/puffball1567/kinmokusei/internal/source"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeExportBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, main, dep, want string }{
		{"private function", `import { hidden } from "./dep";function result():int64{return hidden();}`, `export function visible():int64{return hidden();}function hidden():int64{return 1;}`, "does not export"},
		{"private constant", `import { hidden } from "./dep";function result():int64{return hidden;}`, `export const visible:int64=1;const hidden:int64=2;`, "does not export"},
		{"private type", `import { Hidden } from "./dep";function result():int64{return int64(Hidden(1));}`, `export {};type Hidden=distinct int64;`, "does not export"},
		{"empty list", `import { visible } from "./dep";function result():int64{return visible();}`, `export {};function visible():int64{return 1;}`, "does not export"},
		{"unimported public", `import { visible } from "./dep";function result():int64{return other();}`, `export function visible():int64{return 1;}export function other():int64{return 2;}`, "frontend:"},
		{"missing export", `function result():int64{return 0;}export { missing };`, "", "not a local top-level declaration"},
		{"duplicate export", `export function result():int64{return 0;}export { result };`, "", "duplicate exported name"},
		{"duplicate list", `function result():int64{return 0;}export { result,result };`, "", "duplicate exported name"},
		{"reexport imported name", `import { visible } from "./dep";export { visible };function result():int64{return visible();}`, `export function visible():int64{return 1;}`, "not a local top-level declaration"},
		{"aliased export", `function result():int64{return 0;}export { result as Run };`, "", "frontend:"},
		{"star export", `export * from "./dep";function result():int64{return 0;}`, `export const visible:int64=1;`, "frontend:"},
		{"default export", `export default function result():int64{return 0;}`, "", "frontend:"},
		{"runtime global", `export const value:int64=Read();function Read():int64{return 42;}function result():int64{return value;}`, "", "runtime initialization"},
		{"mutable global", `export let value:int64=42;function result():int64{return value;}`, "", "mutable globals"},
		{"unused private global", `export {};let value:int64=42;function result():int64{return 0;}`, "", "mutable globals"},
		{"string constant", `export const value:string="text";function result():int64{return 0;}`, "", "unsupported scalar type"},
		{"class", `export class Box {} function result():int64{return 0;}`, "", "only top-level scalar functions"},
		{"pointer signature", `export function read(value:*int64):int64{return *value;}function result():int64{return 0;}`, "", "fixed-width scalar"},
		{"C ABI is separate", `export c("read_api") function read():int32{return 1;}export {read};function result():int64{return int64(read());}`, "", "C ABI"},
		{"dependency entry", `import { visible } from "./dep";function run():int64{return visible();}`, `export function visible():int64{return 1;}export function result():int64{return 42;}`, "root modules"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "C ABI is separate" {
				t.Skip("source C ABI exports are lowered by the bridge")
			}
			path := writeModuleSources(t, map[string]string{"main.km": tc.main, "dep.km": tc.dep})
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v", tc.want, err)
			}
		})
	}
}

func TestBridgeExportIdentity(t *testing.T) {
	checked, err := compiler.CheckFiles([]string{"testdata/exports/main.km"})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	before, err := json.Marshal(checked.Program)
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	for i := 0; i < 2; i++ {
		m, err := lower(checked.Program, "result")
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range m.Functions {
			if f.ExportC && f.Symbol != m.Entry {
				t.Fatal("source export became a C ABI export")
			}
		}
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			want = data
		} else if !bytes.Equal(want, data) {
			t.Fatal("exports changed on reuse")
		}
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("export lowering mutated checked AST")
		}
	}
	// Export directives affect checking, not runtime layout or linkage. Once
	// names and visibility are checked, their order cannot alter code identity.
	reordered := *checked.Program
	reordered.Exports = append([]ast.ExportDecl(nil), checked.Program.Exports...)
	for i, j := 0, len(reordered.Exports)-1; i < j; i, j = i+1, j-1 {
		reordered.Exports[i], reordered.Exports[j] = reordered.Exports[j], reordered.Exports[i]
	}
	for _, directives := range [][]ast.ExportDecl{reordered.Exports, nil} {
		reordered.Exports = directives
		m, err := lower(&reordered, "result")
		if err != nil {
			t.Fatal(err)
		}
		data, _, err := kir.Encode(m)
		if err != nil || !bytes.Equal(want, data) {
			t.Fatal("checked visibility changed runtime KIR", err)
		}
	}
	files := map[string]string{}
	for _, name := range []string{"main", "types", "api", "left", "right", "legacy"} {
		data, err := os.ReadFile("testdata/exports/" + name + ".km")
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
		t.Fatal("export identity depends on paths/offsets", err)
	}
}

func TestBridgeExportPerFileAndRoots(t *testing.T) {
	path := writeModuleSources(t, map[string]string{
		"main.km":   `import { Legacy } from "./legacy";export {};function result():int64{return Legacy()+hidden();}function hidden():int64{return 40;}`,
		"legacy.km": `function Legacy():int64{return 2;}`,
		"empty.km":  `export {};function Other():int64{return 99;}`,
	})
	if _, err := CheckAndLower([]string{path, filepath.Join(filepath.Dir(path), "empty.km")}, "result"); err != nil {
		t.Fatal("empty exports leaked across root files", err)
	}
	// A local entry need not be source-exported; an exported dependency is
	// still not an entry unless its file was explicitly supplied as a root.
	if _, err := CheckAndLower([]string{path}, "Legacy"); err == nil {
		t.Fatal("dependency selected as root entry")
	}
}

func TestBridgeExportMetadata(t *testing.T) {
	path := writeModuleSources(t, map[string]string{
		"main.km": `import { Other } from "./dep";export {result,Value};const Value:int64=42;function result():int64{return Value+Other();}`,
		"dep.km":  `export function Other():int64{return 0;}`,
	})
	checked, err := compiler.CheckFiles([]string{path})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	var root, dep ast.ExportDecl
	for _, e := range checked.Program.Exports {
		if e.Span.Path == path {
			root = e
		} else {
			dep = e
		}
	}
	if len(root.Names) != 2 || len(dep.Names) != 1 {
		t.Fatal("fixture missing export metadata")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*ast.ExportDecl)
	}{
		{"missing path", func(e *ast.ExportDecl) { e.Span.Path = "" }},
		{"inline empty", func(e *ast.ExportDecl) { e.Inline = true; e.Names = nil }},
		{"inline multiple", func(e *ast.ExportDecl) { e.Inline = true }},
		{"missing public name", func(e *ast.ExportDecl) { e.Names[0].Name = "" }},
		{"missing use path", func(e *ast.ExportDecl) { e.Names[0].NameSpan.Path = "" }},
		{"missing binding", func(e *ast.ExportDecl) { e.Names[0].ResolvedDeclaration = source.Span{} }},
		{"cross module", func(e *ast.ExportDecl) { e.Names[0].ResolvedDeclaration = dep.Names[0].ResolvedDeclaration }},
		{"wrong linked name", func(e *ast.ExportDecl) { e.Names[0].ResolvedName = "missing" }},
		{"duplicate binding", func(e *ast.ExportDecl) { e.Names[1] = e.Names[0]; e.Names[1].Name = "another" }},
		{"duplicate public name", func(e *ast.ExportDecl) { e.Names[1].Name = e.Names[0].Name }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := root
			bad.Names = append([]ast.ExportName(nil), root.Names...)
			tc.mutate(&bad)
			program := *checked.Program
			program.Exports = []ast.ExportDecl{bad}
			if err := checkLinkedExports(&program); err == nil {
				t.Fatal("incomplete export metadata accepted")
			}
		})
	}
	program := *checked.Program
	program.Exports = []ast.ExportDecl{root, root}
	if err := checkLinkedExports(&program); err == nil {
		t.Fatal("duplicate directives accepted")
	}
	program.Exports = []ast.ExportDecl{{Span: root.Span}}
	if err := checkLinkedExports(&program); err != nil {
		t.Fatal("checked empty export list rejected", err)
	}
}
