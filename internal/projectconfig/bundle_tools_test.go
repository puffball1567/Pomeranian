package projectconfig

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBundleToolDefaults(t *testing.T) {
	bundle := t.TempDir()
	driver := filepath.Join(bundle, "pomec")
	if err := os.WriteFile(driver, nil, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "pomec")
	if err := os.Symlink(driver, link); err != nil {
		t.Fatal(err)
	}
	var koichiro, cxx string
	paths, err := fillToolDefaults(link, &koichiro, &cxx)
	if err != nil || len(paths) != 0 || koichiro != "koichiro" || cxx != "clang++" {
		t.Fatalf("PATH defaults: settings=%q, Koichiro=%q, C++=%q, err=%v", paths, koichiro, cxx, err)
	}
	settings := filepath.Join(bundle, BundleToolsFilename)
	if err := os.WriteFile(settings, []byte(`{"version":1,"tools":{"koichiro":"./tools with spaces/koichiro","cxx":"/opt/llvm/bin/clang++"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err = fillToolDefaults(link, &koichiro, &cxx)
	if err != nil || !slices.Equal(paths, []string{settings}) || koichiro != filepath.Join(bundle, "tools with spaces", "koichiro") || cxx != "/opt/llvm/bin/clang++" {
		t.Fatalf("installed defaults: settings=%q, Koichiro=%q, C++=%q, err=%v", paths, koichiro, cxx, err)
	}
	local := filepath.Join(bundle, LocalToolsFilename)
	if err := os.WriteFile(local, []byte(`{"version":1,"tools":{"koichiro":"./local/koichiro"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err = fillToolDefaults(link, &koichiro, &cxx)
	if err != nil || !slices.Equal(paths, []string{settings, local}) || koichiro != filepath.Join(bundle, "local", "koichiro") || cxx != "/opt/llvm/bin/clang++" {
		t.Fatalf("local override: settings=%q, Koichiro=%q, C++=%q, err=%v", paths, koichiro, cxx, err)
	}
	koichiro = "explicit-checker"
	_, err = fillToolDefaults(link, nil, &cxx)
	if err != nil || koichiro != "explicit-checker" {
		t.Fatalf("explicit selection changed: Koichiro=%q, err=%v", koichiro, err)
	}
	if err = os.WriteFile(settings, []byte(`{"version":1,"tools":{"koichiro":""}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = fillToolDefaults(link, &koichiro, nil); err == nil || !strings.Contains(err.Error(), BundleToolsFilename) {
		t.Fatalf("invalid settings did not identify the failed file: %v", err)
	}
	if err := os.Remove(settings); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte(`{"version":1,"tools":{"cxx":""}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := fillToolDefaults(link, nil, &cxx); err == nil || !strings.Contains(err.Error(), LocalToolsFilename) {
		t.Fatalf("invalid override did not identify the failed file: %v", err)
	}
}
