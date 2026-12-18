package sourcecli

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVersionNeedsNoFrontend(t *testing.T) {
	for _, name := range []string{"pomec", "pomeranian", "hakuryu", "kir-source"} {
		var out, diag bytes.Buffer
		if err := Run(name, []string{"-version"}, nil, &out, &diag); err != nil || out.String() != name+" "+buildinfo.Version+"\n" || diag.Len() != 0 {
			t.Fatal(name, err, out.String(), diag.String())
		}
	}
	for _, args := range [][]string{{"-version", "source.kirsrc"}, {"-version", "-emit", "kir"}} {
		var out bytes.Buffer
		if err := Run("pomeranian", args, nil, &out, &out); err == nil || out.Len() != 0 {
			t.Fatal("mixed version invocation accepted", args, err)
		}
	}
}
func TestBundledFrontendSelection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable-mode fixture")
	}
	dir := t.TempDir()
	driver := filepath.Join(dir, "pomeranian")
	path := filepath.Join(dir, "pomeranian-frontend")
	if got := bundledFrontend(driver); got != "" {
		t.Fatal("missing frontend selected", got)
	}
	if err := os.WriteFile(driver, []byte("driver"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("frontend"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := bundledFrontend(driver); got != "" {
		t.Fatal("nonexecutable frontend selected", got)
	}
	if err := os.Chmod(path, 0700); err != nil {
		t.Fatal(err)
	}
	if got := bundledFrontend(driver); got != path {
		t.Fatal("sibling frontend not selected", got)
	}
	link := filepath.Join(t.TempDir(), "pomeranian")
	if err := os.Symlink(driver, link); err != nil {
		t.Fatal(err)
	}
	if got := bundledFrontend(link); got != path {
		t.Fatal("symlink lost bundle", got)
	}
}
