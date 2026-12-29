package nativecompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargetAndSource(t *testing.T) {
	d, err := parse([]byte(`{
		"version": 1,
		"targets": {
			"linux-x86_64": {
				"compiler":"gcc", "libc":"glibc", "stdlib":"libstdc++",
				"argumentEvaluation":"left-to-right",
				"fileArgumentEvaluation":{"src/parser.cpp":"right-to-left"}
			},
			"windows-x86_64":{"compiler":"clang-cl"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ target, source, order string }{
		{"linux-x86_64", "src/parser.cpp", "right-to-left"},
		{"linux-x86_64", "src/other.cpp", "left-to-right"},
		{"windows-x86_64", "src/parser.cpp", ""},
	} {
		p, ok := d.Lookup(tc.target, tc.source)
		if !ok || p.ArgumentEvaluation != tc.order {
			t.Fatalf("lookup %+v: %+v", tc, p)
		}
	}
	if _, ok := d.Lookup("macos-arm64", "src/parser.cpp"); ok {
		t.Fatal("unexpected cross-target fallback")
	}
}

func TestRejectInvalidDeclarations(t *testing.T) {
	for _, body := range []string{
		`{}`, `null`, `{"version":1,"targets":{}}`, `{"version":2,"targets":{"linux-x86_64":{"libc":"glibc"}}}`,
		`{"version":1,"version":1,"targets":{"linux-x86_64":{"libc":"glibc"}}}`,
		`{"version":1,"targets":{"linux-x86_64":{"libc":"glibc"}}} {}`,
		`{"version":1,"targets":{"linux-x86_64":{"libc":"glibc"},"linux-x86_64":{"libc":"musl"}}}`,
	} {
		if _, err := parse([]byte(body)); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	for _, entry := range []string{
		`"compiler":"gcc","comp\u0069ler":"clang"`, `"Compiler":"gcc"`, `"compiler":null`,
		`"arguments":["-O3"]`, `"command":"anything"`, `"koichiro":false`,
		`"argumentEvaluation":"guess"`, `"fileArgumentEvaluation":{"../a.cpp":"left-to-right"}`,
		`"fileArgumentEvaluation":{"*.cpp":"right-to-left"}`, `"libc":"other"`,
	} {
		if _, err := parse([]byte(`{"version":1,"targets":{"linux-x86_64":{` + entry + `}}}`)); err == nil {
			t.Errorf("accepted %s", entry)
		}
	}
}

func TestOptionalFile(t *testing.T) {
	dir := t.TempDir()
	if d, err := Read(dir); err != nil || d != nil {
		t.Fatal("absent", d, err)
	}
	if err := os.WriteFile(filepath.Join(dir, Filename), []byte(strings.Repeat(" ", maxBytes+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(dir); err == nil {
		t.Fatal("oversized declaration accepted")
	}
}
