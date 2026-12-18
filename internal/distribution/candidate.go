// Package distribution creates local development source snapshots, not releases.
package distribution

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"os"
	"path/filepath"
)

type Options struct{ Root, Bundle, SmokeReport, Output string }
type Metadata struct {
	Schema                 int    `json:"schemaVersion"`
	Product                string `json:"product"`
	Version                string `json:"version"`
	Status                 string `json:"status"`
	RedistributionApproved bool   `json:"redistributionApproved"`
	LicenseFileIncluded    bool   `json:"licenseFileIncluded"`
	SourceTreeSHA256       string `json:"sourceTreeSHA256"`
	BuildManifestSHA256    string `json:"buildManifestSHA256"`
	SmokeReportSHA256      string `json:"smokeReportSHA256"`
	Files                  []File `json:"files"`
}

func bytesDigest(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
func readEvidence(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("evidence must be a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, bundle.MaxManifestBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > bundle.MaxManifestBytes {
		return nil, fmt.Errorf("evidence exceeds size limit")
	}
	return data, nil
}

// Create binds source, built artifacts and completed native checks before it
// makes a local candidate visible. No upload or license grant is performed.
func Create(ctx context.Context, o Options) (Metadata, error) {
	var empty Metadata
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if o.Root == "" || o.Bundle == "" || o.SmokeReport == "" || o.Output == "" {
		return empty, fmt.Errorf("root, bundle, smoke report and new output directory are required")
	}
	root, err := filepath.Abs(o.Root)
	if err != nil {
		return empty, err
	}
	output, err := filepath.Abs(o.Output)
	if err != nil {
		return empty, err
	}
	relative, err := filepath.Rel(root, output)
	if err != nil {
		return empty, err
	}
	for _, name := range append(append([]string{}, sourceRoots...), rootFiles...) {
		if relative == name || len(relative) > len(name) && relative[:len(name)+1] == name+string(filepath.Separator) {
			return empty, fmt.Errorf("candidate output overlaps an archived source root")
		}
	}
	if _, err = os.Lstat(output); err == nil {
		return empty, fmt.Errorf("candidate output already exists")
	} else if !os.IsNotExist(err) {
		return empty, err
	}
	manifestData, err := readEvidence(filepath.Join(o.Bundle, "build-manifest.json"))
	if err != nil {
		return empty, err
	}
	m, err := bundle.Decode(manifestData)
	if err != nil {
		return empty, err
	}
	if err = m.VerifyArtifacts(o.Bundle); err != nil {
		return empty, err
	}
	if err = m.VerifySources(root); err != nil {
		return empty, err
	}
	smokeData, err := readEvidence(o.SmokeReport)
	if err != nil {
		return empty, err
	}
	if err = validateSmoke(smokeData, m, root, bytesDigest(manifestData)); err != nil {
		return empty, err
	}
	files, err := capture(ctx, root)
	if err != nil {
		return empty, err
	}
	data := Metadata{Schema: 1, Product: "Pomeranian", Version: m.Version, Status: "development-candidate", SourceTreeSHA256: treeDigest(files), BuildManifestSHA256: bytesDigest(manifestData), SmokeReportSHA256: bytesDigest(smokeData), Files: files}
	for _, f := range files {
		if f.Path == "LICENSE" || f.Path == "LICENSE.md" {
			data.LicenseFileIncluded = true
		}
	}
	candidate, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return empty, err
	}
	candidate = append(candidate, '\n')
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return empty, err
	}
	stage, err := os.MkdirTemp(filepath.Dir(output), ".pomeranian-candidate-")
	if err != nil {
		return empty, err
	}
	defer os.RemoveAll(stage)
	name := "pomeranian-" + m.Version + "-source.tar.gz"
	if err = writeArchive(ctx, filepath.Join(stage, name), root, "pomeranian-"+m.Version, files, map[string][]byte{"candidate.json": candidate, "release-evidence/build-manifest.json": manifestData, "release-evidence/smoke-report.json": smokeData}); err != nil {
		return empty, err
	}
	after, err := capture(ctx, root)
	if err != nil {
		return empty, err
	}
	if !sameFiles(files, after) {
		return empty, fmt.Errorf("source snapshot changed while packaging")
	}
	if err = m.VerifyArtifacts(o.Bundle); err != nil {
		return empty, err
	}
	if now, err := readEvidence(filepath.Join(o.Bundle, "build-manifest.json")); err != nil || bytesDigest(now) != data.BuildManifestSHA256 {
		return empty, fmt.Errorf("build manifest changed while packaging")
	}
	if now, err := readEvidence(o.SmokeReport); err != nil || bytesDigest(now) != data.SmokeReportSHA256 {
		return empty, fmt.Errorf("smoke report changed while packaging")
	}
	checksum, err := bundle.Digest(filepath.Join(stage, name))
	if err != nil {
		return empty, err
	}
	if err = os.WriteFile(filepath.Join(stage, "candidate.json"), candidate, 0644); err != nil {
		return empty, err
	}
	if err = os.WriteFile(filepath.Join(stage, "SHA256SUMS"), []byte(checksum+"  "+name+"\n"), 0644); err != nil {
		return empty, err
	}
	if err = ctx.Err(); err != nil {
		return empty, err
	}
	if _, err = os.Lstat(output); err == nil {
		return empty, fmt.Errorf("candidate output appeared while packaging")
	} else if !os.IsNotExist(err) {
		return empty, err
	}
	if err = os.Rename(stage, output); err != nil {
		return empty, err
	}
	return data, nil
}
