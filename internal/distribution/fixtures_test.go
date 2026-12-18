package distribution

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (Options, bundle.Manifest) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "source with spaces")
	for _, name := range []string{"go.mod", "README.md", "frontend/cpp/main.cpp", "internal/driver.go", "kir/ir.go", "tools/pomec/main.go", "examples/quickstart/main.kirsrc", "examples/quickstart/numbers.kirsrc", "examples/quickstart/modules.kirsrc", "examples/native-string-arrays/main.kirsrc", "examples/native-string-arrays/api.hpp", "examples/native-string-arrays/selections.json", "scripts/verify-bootstrap.py", "examples/native-build/reference.cpp"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture: "+name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	m := bundle.Manifest{Schema: 1, Product: "Pomeranian", Version: "0.1.0-dev", Host: "linux/amd64", FrontendFlags: []string{"-std=c++20"}, KoichiroSummary: "checked", Artifacts: map[string]string{}, Tools: map[string]string{"go": strings.Repeat("1", 64), "cxx": strings.Repeat("2", 64), "koichiro": strings.Repeat("3", 64)}}
	var err error
	m.SourceFiles, err = bundle.SourceDigests(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pomec", "pomeranian-bindings", "pomeranian-frontend"} {
		path := filepath.Join(dir, name)
		os.WriteFile(path, []byte("fake artifact "+name), 0700)
		m.Artifacts[name], _ = bundle.Digest(path)
	}
	data, _ := json.MarshalIndent(m, "", "  ")
	os.WriteFile(filepath.Join(dir, "build-manifest.json"), data, 0600)
	report := validSmoke(t, root, m, bytesDigest(data))
	raw, _ := json.MarshalIndent(report, "", "  ")
	path := filepath.Join(t.TempDir(), "smoke.json")
	os.WriteFile(path, raw, 0600)
	return Options{Root: root, Bundle: dir, SmokeReport: path, Output: filepath.Join(t.TempDir(), "candidate")}, m
}
func validSmoke(t *testing.T, root string, m bundle.Manifest, manifestHash string) smokeReport {
	t.Helper()
	sources, err := bundle.SmokeSourceDigests(root)
	if err != nil {
		t.Fatal(err)
	}
	scope := checkerScope{Functions: 2, Modeled: 1, Verified: 1, Axes: []string{"ownership", "bounds", "initialisation"}}
	report := smokeReport{Schema: 3, BuildManifest: manifestHash, Version: m.Version, Profile: "linux/amd64-clang-libstdc++", Artifacts: m.Artifacts, Tools: m.Tools, SourceFiles: sources, NativeHeader: scope, Reference: scope, Diagnostics: map[string]string{"invalidSource": "rejected-no-artifact", "missingFrontend": "rejected-no-artifact"}}
	for _, item := range []struct{ name, source string }{{"quickstart", "examples/quickstart/main.kirsrc"}, {"modules", "examples/quickstart/modules.kirsrc"}, {"native-strings", "examples/native-string-arrays/main.kirsrc"}} {
		e := example{Name: item.name, Source: item.source, CPP: strings.Repeat("a", 64), CPPStdout: "42\n", Koichiro: scope}
		for _, mode := range []string{"O0", "O2", "asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2"} {
			run := execution{Mode: mode, Stdout: "42\n"}
			if strings.HasPrefix(mode, "valgrind") {
				run.Memory = []string{"in use at exit: 0 bytes in 0 blocks", "total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated", "ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)"}
			}
			e.Executions = append(e.Executions, run)
		}
		report.Examples = append(report.Examples, e)
	}
	return report
}
