package distribution

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCandidateIsDeterministicAndContainsOnlySources(t *testing.T) {
	o, _ := fixture(t)
	for _, name := range []string{"build/private", "tmp/private", ".git/private", ".aws/private", "dist/private"} {
		path := filepath.Join(o.Root, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte("not archived"), 0600)
	}
	m, err := Create(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if m.RedistributionApproved || m.LicenseFileIncluded || m.Status != "development-candidate" {
		t.Fatal("candidate incorrectly approves redistribution")
	}
	first, err := os.ReadFile(filepath.Join(o.Output, "pomeranian-0.1.0-dev-source.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	sums, _ := os.ReadFile(filepath.Join(o.Output, "SHA256SUMS"))
	if string(sums) != bytesDigest(first)+"  pomeranian-0.1.0-dev-source.tar.gz\n" {
		t.Fatal("invalid checksum sidecar")
	}
	zipped, err := gzip.NewReader(bytes.NewReader(first))
	if err != nil {
		t.Fatal(err)
	}
	defer zipped.Close()
	reader := tar.NewReader(zipped)
	seen := map[string]bool{}
	expected := map[string]File{}
	for _, f := range m.Files {
		expected[f.Path] = f
	}
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(header.Name, "pomeranian-0.1.0-dev/") || header.Typeflag != tar.TypeReg || header.Uid != 0 || header.Gid != 0 || header.ModTime.Unix() != 0 {
			t.Fatal("unsafe or non-normalized tar metadata", header)
		}
		name := strings.TrimPrefix(header.Name, "pomeranian-0.1.0-dev/")
		if !bundle.ValidPath(name) || seen[name] {
			t.Fatal("unsafe or duplicate archive path", name)
		}
		seen[name] = true
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		if f, ok := expected[name]; ok {
			if bytesDigest(data) != f.SHA256 || header.Mode != f.Mode {
				t.Fatal("archived bytes or mode mismatch", name)
			}
		} else if name != "candidate.json" && name != "release-evidence/build-manifest.json" && name != "release-evidence/smoke-report.json" {
			t.Fatal("unexpected archive member", name)
		}
	}
	if len(seen) != len(m.Files)+3 {
		t.Fatal("incomplete source/evidence archive")
	}
	for _, f := range m.Files {
		if strings.HasPrefix(f.Path, "build/") || strings.HasPrefix(f.Path, "tmp/") || strings.HasPrefix(f.Path, "dist/") || strings.HasPrefix(f.Path, ".git/") || strings.HasPrefix(f.Path, ".aws/") {
			t.Fatal("excluded directory archived", f.Path)
		}
	}
	now := time.Now().Add(24 * time.Hour)
	os.Chtimes(filepath.Join(o.Root, "README.md"), now, now)
	os.Chmod(filepath.Join(o.Root, "README.md"), 0600)
	o.Output = filepath.Join(t.TempDir(), "another-name")
	again, err := Create(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(o.Output, "pomeranian-0.1.0-dev-source.tar.gz"))
	if !bytes.Equal(first, second) || m.SourceTreeSHA256 != again.SourceTreeSHA256 {
		t.Fatal("mtime/nonexecutable permission changes affected snapshot bytes")
	}
	if _, err = Create(context.Background(), o); err == nil {
		t.Fatal("existing candidate overwritten")
	}
}
func TestCandidateRejectsPartialNativeVerification(t *testing.T) {
	o, _ := fixture(t)
	raw, err := os.ReadFile(o.SmokeReport)
	if err != nil {
		t.Fatal(err)
	}
	var report smokeReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	scope := &report.Examples[2].Koichiro
	scope.Functions, scope.Modeled, scope.Verified = 48, 10, 7
	raw, err = json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(o.SmokeReport, raw, 0600); err != nil {
		t.Fatal(err)
	}
	_, err = Create(context.Background(), o)
	if err == nil || !strings.Contains(err.Error(), "native-strings") || !strings.Contains(err.Error(), "7/10") {
		t.Fatalf("missing example and verification counts: %v", err)
	}
	if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
		t.Fatal("published a candidate with incomplete verification")
	}
}

func TestCandidateRejectsStaleOrIncompleteEvidence(t *testing.T) {
	for _, mode := range []string{"artifact", "implementation", "new-implementation", "example", "script", "report-version", "missing-mode", "bad-output", "wrong-tool", "wrong-artifact", "missing-axis", "duplicate-mode", "leak", "missing-diagnostic", "old-report", "unknown-field", "bad-manifest-hash", "unmodeled-header", "unmodeled-owner", "unbalanced-allocations"} {
		t.Run(mode, func(t *testing.T) {
			o, _ := fixture(t)
			raw, _ := os.ReadFile(o.SmokeReport)
			var report smokeReport
			json.Unmarshal(raw, &report)
			switch mode {
			case "artifact":
				os.WriteFile(filepath.Join(o.Bundle, "pomec"), []byte("changed"), 0700)
			case "implementation":
				os.WriteFile(filepath.Join(o.Root, "kir/ir.go"), []byte("changed"), 0600)
			case "new-implementation":
				os.WriteFile(filepath.Join(o.Root, "internal/new.go"), []byte("extra"), 0600)
			case "example":
				os.WriteFile(filepath.Join(o.Root, "examples/quickstart/numbers.kirsrc"), []byte("changed import"), 0600)
			case "script":
				os.WriteFile(filepath.Join(o.Root, "scripts/verify-bootstrap.py"), []byte("changed verifier"), 0600)
			case "report-version":
				report.Version = "0.1.1-dev"
			case "missing-mode":
				report.Examples[0].Executions = report.Examples[0].Executions[:5]
			case "bad-output":
				report.Examples[0].Executions[0].Stdout = "wrong\n"
			case "wrong-tool":
				report.Tools["koichiro"] = strings.Repeat("f", 64)
			case "wrong-artifact":
				report.Artifacts["pomec"] = strings.Repeat("f", 64)
			case "missing-axis":
				report.Examples[0].Koichiro.Axes = []string{"ownership", "bounds"}
			case "duplicate-mode":
				report.Examples[0].Executions[1] = report.Examples[0].Executions[0]
			case "leak":
				report.Examples[0].Executions[4].Memory[0] = "in use at exit: 8 bytes in 1 blocks"
			case "missing-diagnostic":
				delete(report.Diagnostics, "missingFrontend")
			case "old-report":
				report.Schema = 0
			case "unknown-field":
				raw = append([]byte(`{"extra":"not accepted",`), raw[1:]...)
			case "bad-manifest-hash":
				report.BuildManifest = strings.Repeat("0", 64)
			case "unmodeled-header":
				report.NativeHeader.Modeled, report.NativeHeader.Verified = 0, 0
			case "unmodeled-owner":
				report.Examples[2].Koichiro.Modeled, report.Examples[2].Koichiro.Verified = 0, 0
			case "unbalanced-allocations":
				report.Examples[0].Executions[4].Memory[1] = "total heap usage: 2 allocs, 1 frees, 76,800 bytes allocated"
			}
			if mode != "unknown-field" {
				raw, _ = json.Marshal(report)
			}
			os.WriteFile(o.SmokeReport, raw, 0600)
			if _, err := Create(context.Background(), o); err == nil {
				t.Fatal("stale/incomplete candidate accepted", mode)
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("failed candidate became visible")
			}
			staged, _ := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomeranian-candidate-*"))
			if len(staged) != 0 {
				t.Fatal("staging leaked")
			}
		})
	}
}
func TestCandidateRejectsSourceLinksAndOverlap(t *testing.T) {
	for _, mode := range []string{"link", "unsupported-file", "overlap", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			o, _ := fixture(t)
			ctx := context.Background()
			switch mode {
			case "link":
				if err := os.Symlink(filepath.Join(o.Root, "README.md"), filepath.Join(o.Root, "examples/link.txt")); err != nil {
					t.Fatal(err)
				}
			case "unsupported-file":
				os.WriteFile(filepath.Join(o.Root, "examples/object.o"), []byte("binary"), 0600)
			case "overlap":
				o.Output = filepath.Join(o.Root, "docs/candidate")
			case "cancel":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if _, err := Create(ctx, o); err == nil {
				t.Fatal("invalid snapshot accepted", mode)
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("invalid snapshot became visible")
			}
		})
	}
}

func TestLicensePresenceDoesNotApproveRedistribution(t *testing.T) {
	o, _ := fixture(t)
	want := map[string]bool{
		"LICENSE": true, "NOTICE": true, "THIRD_PARTY_NOTICES.md": true,
		"docs/licenses/Go-BSD-3-Clause.txt": true,
	}
	for name := range want {
		path := filepath.Join(o.Root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("test fixture: "+name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := Create(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if !data.LicenseFileIncluded || data.RedistributionApproved {
		t.Fatal("license presence was treated as redistribution approval")
	}
	for _, file := range data.Files {
		delete(want, file.Path)
	}
	if len(want) != 0 {
		t.Fatal("missing license or notice files from the source archive inventory", want)
	}
}
