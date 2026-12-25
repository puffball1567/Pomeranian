package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendWideSourceGraph(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct {
		name               string
		leaves             int
		indirect, standard bool
	}{
		{"direct64", 63, false, false},
		{"direct65", 64, false, false},
		{"indirect64", 62, true, false},
		{"indirect65", 63, true, false},
		{"standard65", 63, false, true},
		{"wideDiamond", 256, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			var imports strings.Builder
			for i := 0; i < tc.leaves; i++ {
				path := fmt.Sprintf("leaf%d.pome", i)
				files[path] = fmt.Sprintf("export function value%d(): int64 { return %d }", i, i)
				fmt.Fprintf(&imports, "import { value%d } from \"./%s\";\n", i, path)
			}
			call := fmt.Sprintf("value%d()", tc.leaves-1)
			if tc.standard {
				imports.WriteString("import { clamp } from \"std/numeric\";\n")
				call = "clamp(" + call + ", 0, 42)"
			}
			if tc.indirect {
				files["middle.pome"] = imports.String() + "export function readLast(): int64 { return " + call + " }"
				imports.Reset()
				imports.WriteString(`import { readLast } from "./middle.pome"; import { value0 } from "././leaf0.pome";`)
				call = "readLast() + value0()"
			}
			files["main.pome"] = imports.String() + "function result(): int64 { return " + call + " }"
			dir := writeSourceModules(t, files)
			entry := filepath.Join(dir, "main.pome")
			out, diag, err := invoke(t, frontend, "", "--source-file", entry, "--dependencies")
			if err != nil {
				t.Fatalf("dependencies: %v %s", err, diag)
			}
			want := map[string]bool{}
			for name := range files {
				want["f"+filepath.Join(dir, name)] = true
			}
			if tc.standard {
				want["sstd/numeric"] = true
			}
			for _, dep := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
				if !want[dep] {
					t.Fatalf("unexpected or duplicated dependency %q", dep)
				}
				delete(want, dep)
			}
			if len(want) != 0 {
				t.Fatalf("missing %d dependencies", len(want))
			}
			out, diag, err = invoke(t, frontend, "", "--source-file", entry)
			if err != nil {
				t.Fatalf("compile: %v %s", err, diag)
			}
			if _, err := kir.Decode(out); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendWideNativeDiscovery(t *testing.T) {
	files := map[string]string{}
	var imports strings.Builder
	for i := 0; i < 128; i++ {
		name := fmt.Sprintf("leaf%d.pome", i)
		fmt.Fprintf(&imports, "import { value%d } from \"./%s\";\n", i, name)
		files[name] = fmt.Sprintf("export function value%d(): int64 { return 1 }", i)
	}
	files["leaf127.pome"] = `import cpp { measure } from "metrics"; export function value127(): int64 { return measure() }`
	files["main.pome"] = imports.String() + "function result(): int64 { return value127() }"
	entry := filepath.Join(writeSourceModules(t, files), "main.pome")
	out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", entry, "--cpp-imports")
	if err != nil || string(out) != "metrics\x00measure\x00" {
		t.Fatalf("discovery: %v %q %s", err, out, diag)
	}
}

func TestCPPFrontendWideReexports(t *testing.T) {
	files := map[string]string{"main.pome": `import { v299 } from "./index.pome"; function result(): int64 { return v299() }`}
	var index strings.Builder
	for i := 0; i < 300; i++ {
		name := fmt.Sprintf("leaf%d.pome", i)
		files[name] = fmt.Sprintf("export function v%d(): int64 { return %d }", i, i)
		fmt.Fprintf(&index, "export { v%d } from \"./%s\";\n", i, name)
	}
	files["index.pome"] = index.String()
	dir := writeSourceModules(t, files)
	out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatalf("reexports: %v %s", err, diag)
	}
	if _, err := kir.Decode(out); err != nil {
		t.Fatal(err)
	}
}

func TestCPPFrontendSourceGraphBudgets(t *testing.T) {
	for _, tc := range []struct {
		name, diagnostic string
		files            map[string]string
	}{
		{"local exports", "256 local export", map[string]string{"main.pome": strings.Repeat("export { x };\n", 257)}},
		{"named list", "256 names", map[string]string{"main.pome": "import {" + strings.Repeat("x,", 257) + "} from \"./other.pome\";"}},
		{"file bytes", "1 MiB", map[string]string{"main.pome": strings.Repeat(" ", (1<<20)+1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeSourceModules(t, tc.files)
			if got := sourceImportDiagnostic(t, filepath.Join(dir, "main.pome"), dir); !strings.Contains(got, tc.diagnostic) {
				t.Fatalf("expected %q in %q", tc.diagnostic, got)
			}
		})
	}
}
