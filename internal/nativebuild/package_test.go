package nativebuild

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPackageChecksConfiguredUnitBeforeBuild(t *testing.T) {
	for _, mode := range []string{"accepted", "parallel", "red", "checker-mutates"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			o.Source.Library = "sample"
			if mode == "parallel" {
				o.Jobs = 3
			}
			tools := PackageTools{CMake: o.CXX, Ninja: o.CXX}
			t.Setenv("POMEC_NATIVE_CASE", mode)
			var log bytes.Buffer
			err := Package(context.Background(), o, tools, &log)
			want := []string{"frontend", "configure", "control", "check"}
			if mode == "accepted" || mode == "parallel" {
				phase := "build"
				if mode == "parallel" {
					phase = "parallel-3"
				}
				want = append(want, phase, "install")
				if err != nil {
					t.Fatal(err, log.String())
				}
				if info, err := os.Stat(o.Output); err != nil || !info.IsDir() {
					t.Fatal("accepted package did not publish its prefix")
				}
			} else {
				if err == nil {
					t.Fatal("failed gate was accepted")
				}
				if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
					t.Fatal("failed check published a prefix")
				}
			}
			if got := phases(t, calls); !reflect.DeepEqual(got, want) {
				t.Fatalf("phases = %v, want %v", got, want)
			}
			staging, err := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomec-package-*"))
			if err != nil || len(staging) != 0 {
				t.Fatal("package staging remained on disk", staging, err)
			}
		})
	}
}

func TestPackageRejectsUnqualifiedDependencyTargets(t *testing.T) {
	for _, value := range []string{"fmt", "fmt=fmt", "fmt=fmt::fmt;bad", "fmt)=fmt::fmt", "fmt=fmt::fmt\n"} {
		if _, err := parseTargets([]string{value}); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
	targets, err := parseTargets([]string{"fmt=fmt::fmt"})
	if err != nil || len(targets) != 1 || !strings.HasPrefix(targets[0].Target, "fmt::") {
		t.Fatalf("discarded valid dependency target: %v %v", targets, err)
	}
}

func TestPackageCInterface(t *testing.T) {
	for _, tc := range []struct {
		mode    string
		shared  bool
		message string
	}{
		{"cpp-only", false, ""},
		{"cpp-only", true, "requires at least one export c"},
		{"changed-header", false, "differs from generated"},
		{"missing-header", false, "missing or invalid package header"},
		{"red", true, "koichiro"},
		{"accepted", true, "libsample.so"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			o, calls := fixture(t)
			o.Source.Library = "sample"
			t.Setenv("POMEC_NATIVE_CASE", tc.mode)
			var log bytes.Buffer
			err := Package(context.Background(), o, PackageTools{CMake: o.CXX, Ninja: o.CXX, CShared: tc.shared}, &log)
			if tc.message == "" {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(o.Output, "include/sample.h")); !os.IsNotExist(err) {
					t.Fatal("unexpected C header")
				}
				return
			}
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.message) {
				t.Fatal(err, log.String())
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("published invalid package")
			}
			if tc.shared && tc.mode != "accepted" && strings.Contains(strings.Join(phases(t, calls), " "), "build") {
				t.Fatal("built rejected library")
			}
		})
	}
}

func TestExportMapRequiresIdentifiers(t *testing.T) {
	if err := writeExportMap(t.TempDir(), []string{"good", "bad*"}); err == nil {
		t.Fatal("accepted linker wildcard")
	}
}
