package projectconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandExcludesConcurrentBuildStaging(t *testing.T) {
	root := t.TempDir()
	c := Config{Path: filepath.Join(root, "pomec.json")}
	for _, name := range []string{"native/a.cpp", "out/.pomec-build-123/bridge-0/bridge.cpp"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := c.Expand([]string{"**/*.cpp"}, true)
	if err != nil || len(got) != 1 || got[0] != filepath.Join(root, "native/a.cpp") {
		t.Fatal(got, err)
	}
}
