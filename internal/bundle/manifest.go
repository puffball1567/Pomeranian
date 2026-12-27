// Package bundle defines build provenance shared by bootstrap and distribution.
package bundle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

const MaxManifestBytes = 8 << 20

var versionPattern = regexp.MustCompile(`^[0-9]+[.][0-9]+[.][0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$`)

func ValidVersion(version string) bool {
	return len(version) <= 64 && versionPattern.MatchString(version)
}

type Manifest struct {
	Schema          int               `json:"schemaVersion"`
	Product         string            `json:"product"`
	Version         string            `json:"version"`
	Host            string            `json:"host"`
	FrontendFlags   []string          `json:"frontendFlags"`
	SourceFiles     map[string]string `json:"sourceFiles"`
	Artifacts       map[string]string `json:"artifacts"`
	Tools           map[string]string `json:"toolSHA256"`
	KoichiroSummary string            `json:"koichiroSummary"`
}

// CompilerName preserves the artifact identity in historical manifests. New
// builds use pomec; the remaining sibling artifacts keep their product names.
func (m Manifest) CompilerName() string {
	if _, ok := m.Artifacts[buildinfo.CompilerCommand]; ok {
		return buildinfo.CompilerCommand
	}
	return "pomeranian"
}

func Decode(data []byte) (Manifest, error) {
	var m Manifest
	if len(data) > MaxManifestBytes {
		return m, fmt.Errorf("build manifest exceeds size limit")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return m, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return m, fmt.Errorf("build manifest requires one JSON document")
	}
	return m, m.Validate()
}
func Read(dir string) (Manifest, []byte, error) {
	f, err := os.Open(filepath.Join(dir, "build-manifest.json"))
	if err != nil {
		return Manifest{}, nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxManifestBytes+1))
	if err != nil {
		return Manifest{}, nil, err
	}
	m, err := Decode(data)
	return m, data, err
}
func (m Manifest) Validate() error {
	if m.Schema != 1 || m.Product != "Pomeranian" || !ValidVersion(m.Version) || m.Host == "" || m.KoichiroSummary == "" || len(m.SourceFiles) == 0 {
		return fmt.Errorf("incomplete or unsupported build manifest")
	}
	toolCount := 3
	if digest, present := m.Tools["koichiro-c"]; present {
		if !ValidDigest(digest) {
			return fmt.Errorf("invalid tool digest for koichiro-c")
		}
		toolCount++
	}
	if len(m.Artifacts) != 3 || len(m.Tools) != toolCount {
		return fmt.Errorf("incomplete artifact/tool inventory")
	}
	for _, name := range []string{m.CompilerName(), "pomeranian-bindings", "pomeranian-frontend"} {
		if !ValidDigest(m.Artifacts[name]) {
			return fmt.Errorf("invalid artifact digest for %s", name)
		}
	}
	for _, name := range []string{"go", "cxx", "koichiro"} {
		if !ValidDigest(m.Tools[name]) {
			return fmt.Errorf("invalid tool digest for %s", name)
		}
	}
	for name, hash := range m.SourceFiles {
		if !ValidPath(name) || !ValidDigest(hash) {
			return fmt.Errorf("invalid source inventory entry")
		}
	}
	return nil
}
func (m Manifest) VerifyArtifacts(dir string) error {
	if err := m.Validate(); err != nil {
		return err
	}
	for name, want := range m.Artifacts {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("bundle artifact is not a regular file: %s", name)
		}
		got, err := Digest(path)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("bundle artifact changed: %s", name)
		}
	}
	return nil
}
func (m Manifest) VerifySources(root string) error {
	if err := m.Validate(); err != nil {
		return err
	}
	current, err := SourceDigests(root)
	if err != nil {
		return err
	}
	if !SameDigests(m.SourceFiles, current) {
		return fmt.Errorf("build manifest does not match the current implementation inventory")
	}
	return nil
}
