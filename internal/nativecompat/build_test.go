package nativecompat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestBuildInsteadOfOrder(t *testing.T) {
	dir := t.TempDir()
	var d *Declaration
	if name, err := d.Compiler("linux-x86_64"); name != "clang" || err != nil {
		t.Fatal(name, err)
	}
	put(t, dir, Filename, `{"version":1,"build":{"system":"cmake","compiler":"gcc","compilerVersion":"14","standard":"c++20","options":{"BUILD_SHARED_LIBS":true}}}`)
	d, err := Read(dir)
	if err != nil || !d.ValidLock() || d.Build.Options["BUILD_SHARED_LIBS"] != true {
		t.Fatal(d, err)
	}
	p, ok := d.Lookup("linux-x86_64", "src/parser.cpp")
	if !ok || p.Compiler != "gcc" || p.ArgumentEvaluation != "" {
		t.Fatal(p)
	}
	if err = d.CheckHosted("linux-x86_64"); err == nil || !strings.Contains(err.Error(), "gcc") {
		t.Fatal(err)
	}
	for _, body := range []string{`{}`, `{"system":"cmake","command":"make"}`, `{"compilerVersion":"14"}`, `{"compiler":"gcc","compiler":"clang"}`, `{"options":{"HOOK":[]}}`, `{"standard":"not-a-standard"}`} {
		if _, err := parse([]byte(`{"version":1,"build":` + body + `}`)); err == nil {
			t.Fatal(body)
		}
	}
}

func TestCommandDatabase(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, DatabaseName, `[
	{"directory":"build","file":"../src/a.cpp","command":"ccache \"/usr/bin/g++-14\" -std=c++20 -DSECRET=private -c ../src/a.cpp"},
	{"directory":".","file":"src/b.cpp","arguments":["/bin/clang++-18","-std=c++17","-stdlib=libc++","--target=x86_64-linux-gnu","-c","src/b.cpp"]}
	]`)
	d, err := Read(dir)
	if err != nil || !d.ValidLock() || len(d.Database.Commands) != 2 {
		t.Fatal(d, err)
	}
	if _, err = d.Compiler("linux-x86_64"); err == nil {
		t.Fatal("mixed compiler families")
	}
	data, err := json.Marshal(d)
	if err != nil || strings.Contains(string(data), "SECRET") || strings.Contains(string(data), "/usr/bin") {
		t.Fatal(string(data), err)
	}
	for _, tc := range []struct{ file, family, version, std string }{{"a.cpp", "gcc", "14", "c++20"}, {"b.cpp", "clang", "18", "c++17"}} {
		d, err = ReadForSources(dir, []string{filepath.Join(dir, "src", tc.file)})
		if err != nil || len(d.Database.Commands) != 1 {
			t.Fatal(d, err)
		}
		c := d.Database.Commands[0]
		if c.Compiler != tc.family || c.CompilerVersion != tc.version || c.Standard != tc.std {
			t.Fatal(c)
		}
	}
	put(t, dir, Filename, `{"version":1,"build":{"compiler":"clang"}}`)
	if _, err = Read(dir); err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatal(err)
	}
}

func TestDriverResolution(t *testing.T) {
	for driver, want := range map[string]string{"gcc": "gcc", "g++": "gcc", "x86_64-linux-gnu-g++-13": "gcc", "clang++-16": "clang", "clang-cl.exe": "clang-cl", "cl.exe": "msvc", "cc": "unknown", "notgcc": "unknown"} {
		if got, _ := Driver(driver); got != want {
			t.Fatal(driver, got)
		}
	}
	dir := t.TempDir()
	put(t, dir, DatabaseName, `[{"file":"f.cc","directory":".","arguments":["c++","-c","f.cc"]}]`)
	d, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.CheckHosted("linux-x86_64"); err == nil || !strings.Contains(err.Error(), "build.compiler") {
		t.Fatal(err)
	}
	put(t, dir, Filename, `{"version":1,"build":{"compiler":"clang++"}}`)
	d, err = Read(dir)
	if err != nil || d.CheckHosted("linux-x86_64") != nil {
		t.Fatal(d, err)
	}
	for _, s := range []string{`{}`, `[{}]`, `[{"file":"a","directory":".","command":"gcc; echo bad"}]`, `[{"file":"a","directory":".","command":"clang","command":"gcc"}]`, `[] false`} {
		if _, err := readCommands([]byte(s), dir, nil); err == nil {
			t.Fatal(s)
		}
	}
}

func TestCompilerPerTarget(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, DatabaseName, `[
		{"directory":".","file":"a.cpp","arguments":["g++","--target=aarch64-linux-gnu"]},
		{"directory":".","file":"a.cpp","arguments":["clang-cl","-target","x86_64-pc-windows-msvc"]},
		{"directory":".","file":"a.cpp","command":"clang++ --target=x86_64-unknown-linux-gnu"}]`)
	d, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]string{"linux-x86_64": "clang", "linux-arm64": "gcc", "windows-x86_64": "clang-cl"} {
		if name, err := d.Compiler(target); err != nil || name != want {
			t.Fatal(target, name, err)
		}
	}
}

func TestBuildCommandConflicts(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, Filename, `{"version":1,"build":{"compiler":"clang","compilerVersion":"18.1","standard":"c++20"}}`)
	for _, cmd := range []string{"clang++-18 -std=c++17", "clang++-17 -std=c++20"} {
		put(t, dir, DatabaseName, `[{"directory":".","file":"x.cpp","command":"`+cmd+`"}]`)
		if _, err := Read(dir); err == nil || !strings.Contains(err.Error(), "conflicts") {
			t.Fatal(cmd, err)
		}
	}
	put(t, dir, DatabaseName, `[{"directory":".","file":"x.c","command":"clang-18 -std=c11"}]`)
	if _, err := Read(dir); err != nil {
		t.Fatal(err)
	}
}
