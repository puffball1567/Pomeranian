package nativebuild

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerSelectionBeforeNativeTools(t *testing.T) {
	for _, tc := range []struct{ name, driver, manifest, database string }{
		{"driver", "g++-14", "", ""},
		{"build", "", `{"version":1,"build":{"compiler":"gcc"}}`, ""},
		{"database", "", "", `[{"directory":".","file":"x.cpp","arguments":["gcc","-c","x.cpp"]}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, log := fixture(t)
			dir := filepath.Dir(o.Source.SourceFile)
			o.Source.PackageProject = filepath.Join(dir, "pomec.json")
			if tc.driver != "" {
				o.CXX = tc.driver
			}
			for file, data := range map[string]string{"pomec.compat.json": tc.manifest, "compile_commands.json": tc.database} {
				if data != "" {
					if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			err := Build(context.Background(), o, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "gcc") {
				t.Fatal(err)
			}
			if _, err = os.Stat(log); !os.IsNotExist(err) {
				t.Fatal("unexpected native tool", err)
			}
		})
	}
}

func TestLocalCompilerAlternative(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "x86_64-linux-gnu-g++-14")
	if err := os.WriteFile(target, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	o := Options{CXX: filepath.Join(dir, "c++")}
	if err := os.Symlink(target, o.CXX); err != nil {
		t.Fatal(err)
	}
	if err := o.CheckCompiler(); err == nil || !strings.Contains(err.Error(), "gcc") {
		t.Fatal(err)
	}
}

func TestDefaultCompiler(t *testing.T) {
	var o Options
	if err := o.prepareCompiler(); err != nil || o.CXX != "clang++" {
		t.Fatal(o.CXX, err)
	}
}
