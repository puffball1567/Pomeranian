package sourcepackagecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutdatedEmptyProject(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
		fail bool
	}{
		{nil, "No outdated source packages", false},
		{[]string{"--all", "--json"}, "[]", false},
		{[]string{"unknown"}, "not installed", true},
		{[]string{"--json", "-source", "vcpkg"}, "only to Git", true},
	} {
		var out bytes.Buffer
		err := Run(context.Background(), "outdated", append([]string{"-project", project}, tc.args...), &out, &out)
		if (err != nil) != tc.fail {
			t.Fatal(err, out.String())
		}
		if err != nil {
			out.WriteString(err.Error())
		}
		if !strings.Contains(out.String(), tc.want) {
			t.Fatal(out.String())
		}
	}
	if err := Run(context.Background(), "install", []string{"-project", project, "--dry-run", "vcpkg:demo"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "only to Git") {
		t.Fatal(err)
	}
	items, err := os.ReadDir(root)
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
}
