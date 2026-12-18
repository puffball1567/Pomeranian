package kirbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeLibraryBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		{"implicit", "function run():int64{return 42;}", "explicit root"},
		{"empty", "export {};function run():int64{return 42;}", "explicit root"},
		{"constant", "export const value:int64=42;", "require functions"},
		{"type", "export alias Count=int64;", "require functions"},
		{"enum", "export enum Count:int64{Ready}", "require functions"},
		{"generic", "export function id<T>(x:T):T{return x;}", "concrete scalar wrapper"},
		{"named parameter", "type Count=distinct int64;export function read(x:Count):int64{return int64(x);}", "public parameters"},
		{"named result", "type Count=distinct int64;export function read():Count{return Count(1);}", "public results"},
		{"alias parameter", "alias Count=int64;export function read(x:Count):int64{return x;}", "public parameters"},
		{"array", "export function read(x:[2]int64):int64{return x[0];}", "public parameters"},
		{"callback", "export function read(f:(x:int64)=>int64):int64{return f(0);}", "public parameters"},
		{"case collision", "export function read():int64{return 1;}export function Read():int64{return 2;}", "duplicate public"},
		{"unused runtime global", "const x:int64=value();function value():int64{return 42;}export function read():int64{return 1;}", "runtime initialization"},
		{"C ABI", "export c(\"read_api\") function read():int32{return 1;}export {read};", "C ABI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeModuleSources(t, map[string]string{"main.km": tc.code})
			m, err := CheckAndLowerLibrary([]string{path})
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v", tc.want, err)
			}
		})
	}
	if _, err := CheckAndLowerLibrary(nil); err == nil {
		t.Fatal("empty inputs")
	}
	if _, err := lowerLibrary(nil, nil); err == nil {
		t.Fatal("nil program")
	}
}

func TestBridgeLibraryIdentityAndRoots(t *testing.T) {
	files := map[string]string{"main.km": `import { twice } from "./dep";export const compute=(x:int64):int64=>twice(x)+2;`, "dep.km": `export function twice(x:int64):int64{return x*2;}`, "extra.km": `export function other():boolean{return true;}`}
	var previous []byte
	for i := 0; i < 2; i++ {
		path := writeModuleSources(t, files)
		checked, err := compiler.CheckFiles([]string{path})
		if err != nil || len(checked.Diagnostics) != 0 {
			t.Fatalf("%v %+v", err, checked.Diagnostics)
		}
		before, _ := json.Marshal(checked.Program)
		for j := 0; j < 2; j++ {
			m, err := lowerLibrary(checked.Program, []string{path})
			if err != nil {
				t.Fatal(err)
			}
			if len(m.Exports) != 1 || m.Exports[0].Name != "compute" {
				t.Fatalf("dependency leaked: %+v", m.Exports)
			}
			encoded, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if previous != nil && !bytes.Equal(previous, encoded) {
				t.Fatal("library relocation/reuse changed identity")
			}
			previous = encoded
		}
		after, _ := json.Marshal(checked.Program)
		if !bytes.Equal(before, after) {
			t.Fatal("library lowering mutated frontend AST")
		}
		extra := filepath.Join(filepath.Dir(path), "extra.km")
		if _, err := os.Stat(extra); err != nil {
			t.Fatal(err)
		}
		m, err := CheckAndLowerLibrary([]string{path, extra})
		if err != nil || len(m.Exports) != 2 {
			t.Fatalf("multiple roots: %v %+v", err, m.Exports)
		}
		// Root visibility never inherits a dependency's public declarations.
		if err := os.WriteFile(path, []byte(`import { twice } from "./dep";export {};function run():int64{return twice(2);}`), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := CheckAndLowerLibrary([]string{path}); err == nil || !strings.Contains(err.Error(), "explicit root") {
			t.Fatalf("dependency-only API: %v", err)
		}
	}
}
