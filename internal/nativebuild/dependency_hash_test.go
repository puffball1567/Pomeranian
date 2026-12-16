package nativebuild

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDependencyHashesRequireACompleteRule(t *testing.T) {
	dir := t.TempDir()
	d := filepath.Join(dir, "program.d")
	h := filepath.Join(dir, "part 1.hpp")
	save := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save(h, "// first\n")
	save(d, "unit: program.cpp \\\n part\\ 1.hpp\n")
	a, err := dependencyHashes(d, "program.cpp")
	if err != nil || len(a) != 1 || a[h] == "" {
		t.Fatal(a, err)
	}
	save(h, "// second\n")
	b, err := dependencyHashes(d, "program.cpp")
	if err != nil || a[h] == b[h] {
		t.Fatal(b, err)
	}
	for _, rule := range []string{"", "unit: other.cpp", "unit: program.cpp missing.hpp", "unit: program.cpp\nother: file", "unit: program.cpp a$FILE"} {
		save(d, rule)
		if _, err := dependencyHashes(d, "program.cpp"); err == nil {
			t.Fatal("accepted incomplete dependency rule", rule)
		}
	}
}
