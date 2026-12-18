package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sourceImportDiagnostic(t *testing.T, entry string, moduleRoot string) string {
	t.Helper()
	frontend := buildFrontend(t)
	_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend:   frontend,
		SourceFile: entry,
		ModuleRoot: moduleRoot,
		Emit:       "kir",
	}, nil)
	if err == nil {
		t.Fatal("invalid source import unexpectedly produced KIR")
	}
	return err.Error()
}

func TestCPPFrontendSourceImportRejections(t *testing.T) {
	root := writeSourceModules(t, map[string]string{
		"main.kirsrc":      `import { Secret } from "./private.kirsrc";function result():int64{return 0;}`,
		"private.kirsrc":   `function Secret():int64{return 1;}`,
		"cycle-a.kirsrc":   `import { B } from "./cycle-b.kirsrc";export function A():int64{return B();}`,
		"cycle-b.kirsrc":   `import { A } from "./cycle-a.kirsrc";export function B():int64{return A();}`,
		"duplicate.kirsrc": `import { F as Local } from "./public.kirsrc";import { F as Local } from "./public.kirsrc";function result():int64{return Local();}`,
		"conflict.kirsrc":  `import { F } from "./public.kirsrc";function F():int64{return 2;}function result():int64{return F();}`,
		"nested.kirsrc":    `function result():int64{import { F } from "./public.kirsrc";return 0;}`,
		"missing.kirsrc":   `import { F } from "./absent.kirsrc";function result():int64{return 0;}`,
		"public.kirsrc":    `export function F():int64{return 1;}`,
		"sub/main.kirsrc":  `import { F } from "../../outside.kirsrc";function result():int64{return F();}`,
		"rooted.kirsrc":    `function result():int64{return 0;}`,
	})
	if err := os.WriteFile(filepath.Join(filepath.Dir(root), "outside.kirsrc"), []byte(`export function Outside():int64{return 3;}`), 0600); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "main.kirsrc")
	cases := []struct {
		name, file, root, want string
	}{
		{"unexported name", entry, "", "source function or constant is not exported: Secret"},
		{"missing dependency", filepath.Join(root, "missing.kirsrc"), "", "cannot resolve source file"},
		{"duplicate import binding", filepath.Join(root, "duplicate.kirsrc"), "", "duplicate source import binding: Local"},
		{"declaration collision", filepath.Join(root, "conflict.kirsrc"), "", "source import conflicts with declaration: F"},
		{"nested import", filepath.Join(root, "nested.kirsrc"), "", "source imports must be top-level declarations"},
		{"outside module root", filepath.Join(root, "sub/main.kirsrc"), "", "source file escapes module root"},
		{"entry outside explicit root", filepath.Join(root, "rooted.kirsrc"), filepath.Join(root, "sub"), "source file escapes module root"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			message := sourceImportDiagnostic(t, tc.file, tc.root)
			if !strings.Contains(message, tc.want) {
				t.Fatalf("diagnostic %q does not contain %q", message, tc.want)
			}
		})
	}

	cycle := filepath.Join(root, "cycle-a.kirsrc")
	first := sourceImportDiagnostic(t, cycle, "")
	second := sourceImportDiagnostic(t, cycle, "")
	if !strings.Contains(first, "cyclic source import: cycle-a.kirsrc -> cycle-b.kirsrc -> cycle-a.kirsrc") {
		t.Fatalf("unexpected cycle diagnostic: %s", first)
	}
	if first != second {
		t.Fatalf("cycle diagnostic is not deterministic:\nfirst: %s\nsecond: %s", first, second)
	}
}

func TestCPPFrontendSourceImportSymlinkCannotEscapeRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "modules")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "outside.kirsrc")
	if err := os.WriteFile(outside, []byte(`export function F():int64{return 1;}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "linked.kirsrc")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	entry := filepath.Join(root, "main.kirsrc")
	if err := os.WriteFile(entry, []byte(`import { F } from "./linked.kirsrc";function result():int64{return F();}`), 0600); err != nil {
		t.Fatal(err)
	}
	message := sourceImportDiagnostic(t, entry, "")
	if !strings.Contains(message, "source file escapes module root") {
		t.Fatalf("symlink target outside module root was not rejected: %s", message)
	}
}
