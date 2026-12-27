package nativecompat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildInputDiscovery(t *testing.T) {
	for _, tc := range []struct{ file, text, family, standard, stdlib, version string }{
		{"CMakeLists.txt", `project(example LANGUAGES CXX)
# set(CMAKE_CXX_COMPILER g++)
set(CMAKE_CXX_COMPILER "/bin/clang++-18" CACHE FILEPATH "driver")
target_compile_features(example PUBLIC
  cxx_std_20)
add_compile_options(-stdlib=libc++ -DSECRET=token)
option(BUILD_SHARED_LIBS "shared libraries" ON)`, "clang", "c++20", "libc++", "18"},
		{"Makefile", "CXX ?= g++-13\nCXXFLAGS += -std=gnu++17 -DSECRET=token\n", "gcc", "gnu++17", "", "13"},
		{"GNUmakefile", "app:\n\t@ccache clang++ -std=c++23 -c x.cpp\n", "clang", "c++23", "", ""},
		{"build.sh", "#!/bin/sh\nexport CC=gcc-14\nCFLAGS='-std=c17 -DSECRET=token'\n", "gcc", "c17", "", "14"},
		{"build.sh", "cmake -S . -B build -DCMAKE_CXX_COMPILER=clang++ -DCMAKE_CXX_STANDARD:STRING=20", "clang", "c++20", "", ""},
	} {
		t.Run(tc.file, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, tc.file, tc.text)
			d, err := ReadPackage(dir)
			if err != nil || d == nil || !d.ValidLock() {
				t.Fatal(d, err)
			}
			got, err := d.Select("linux-x86_64", Settings{})
			if err != nil || got.Compiler != tc.family || got.Standard != tc.standard || got.Stdlib != tc.stdlib || len(got.Missing) != 0 {
				t.Fatal(got, err)
			}
			input := d.Inputs[tc.file]
			if len(input.Commands) == 0 || input.Commands[0].CompilerVersion != tc.version {
				t.Fatal(input)
			}
			if tc.file == "CMakeLists.txt" && (input.Shared == nil || !*input.Shared) {
				t.Fatal(input)
			}
			data, _ := json.Marshal(d)
			if strings.Contains(string(data), "SECRET") || strings.Contains(string(data), "/bin/") {
				t.Fatal(string(data))
			}
		})
	}
}

func TestDiscoveryNeverRunsScript(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "marker")
	put(t, dir, "build.sh", "CXX=$(touch "+marker+")\nCXXFLAGS='-std=$STD -stdlib=$LIB'\n")
	d, err := ReadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("executed shell script", err)
	}
	r, err := d.Select("linux-x86_64", Settings{})
	if err != nil || strings.Join(r.Missing, ",") != "compiler,standard,stdlib" || r.Check("demo") == nil {
		t.Fatal(r, err)
	}
	settings := Settings{Compiler: "clang", Standard: "c++17", Stdlib: "libstdc++"}
	r, err = d.Select("linux-x86_64", settings)
	if err != nil || r.Settings != settings || r.Check("demo") != nil {
		t.Fatal(r, err)
	}
	put(t, dir, DatabaseName, `[{"file":"x.cpp","directory":".","command":"g++ -std=c++20 -c x.cpp"}]`)
	d, err = ReadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err = d.Select("linux-x86_64", Settings{})
	if err != nil || r.Compiler != "gcc" || len(r.Missing) > 0 {
		t.Fatal(r, err)
	}
	if _, err = d.Select("linux-x86_64", settings); err == nil {
		t.Fatal("conflicting hint accepted")
	}
}

func TestBuildInputRestrictions(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "Makefile", "CXX=g++")
	put(t, dir, "build.sh", "clang++ -std=c++17")
	d, err := ReadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.Select("linux-x86_64", Settings{}); err == nil {
		t.Fatal("mixed compiler families accepted")
	}
	if err = os.Symlink("Makefile", filepath.Join(dir, "CMakeLists.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err = ReadPackage(dir); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestConditionalCompilerRequiresEvidence(t *testing.T) {
	for name, body := range map[string]string{
		"CMakeLists.txt": "if(WIN32)\nset(CMAKE_CXX_COMPILER cl)\nelse()\nset(CMAKE_CXX_COMPILER clang++)\nendif()",
		"Makefile":       "ifdef LEGACY\nCXX = g++\nendif",
		"build.sh":       "if test -e legacy; then\nexport CXX=g++\nfi",
	} {
		dir := t.TempDir()
		put(t, dir, name, body)
		d, err := ReadPackage(dir)
		if err != nil {
			t.Fatal(err)
		}
		r, err := d.Select("linux-x86_64", Settings{})
		if err != nil || r.Compiler != "" || len(r.Missing) != 1 {
			t.Fatal(name, r, err)
		}
		r, err = d.Select("linux-x86_64", Settings{Compiler: "clang", CompilerVersion: "18"})
		if err != nil || r.Compiler != "clang" || r.CompilerVersion != "18" || len(r.Missing) != 0 {
			t.Fatal(name, r, err)
		}
	}
}
