// Package sourcepackages manages source dependencies pinned to Git commits.
package sourcepackages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/nativecompat"
	"github.com/puffball1567/pomeranian/internal/sourceartifact"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const lockName = "pomec.lock.json"
const maxPackages = 32
const maxPackageGraph = 64
const maxPackageDepth = 32
const lockFileLimit = 1 << 20

var packageName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)
var commitID = regexp.MustCompile(`^[0-9a-f]{40}$`)

func LockPath(project string) string {
	return filepath.Join(filepath.Dir(project), lockName)
}

type dependency struct {
	Native        *nativecompat.Selection   `json:"native,omitempty"`
	Repository    string                    `json:"repository"`
	Requirement   string                    `json:"requirement"`
	Entry         string                    `json:"entry"`
	Version       string                    `json:"version"`
	Commit        string                    `json:"commit"`
	Tree          string                    `json:"sha256"`
	Manifest      string                    `json:"manifestSha256,omitempty"`
	Compatibility *nativecompat.Declaration `json:"compatibility,omitempty"`
	Children      map[string]dependency     `json:"dependencies,omitempty"`
}

type lockFile struct {
	Vcpkg    map[string]vcpkgRecord `json:"vcpkg,omitempty"`
	Version  int                    `json:"version"`
	Packages map[string]dependency  `json:"packages"`
}

func validName(name string) bool {
	return name != "std" && packageName.MatchString(name)
}

func sourcePath(path string) bool {
	return bundle.ValidPath(path) && (strings.HasSuffix(path, ".pome") || strings.HasSuffix(path, ".kirsrc"))
}

func repositoryPath(projectDir, repository string) (string, error) {
	if repository == "" || strings.ContainsAny(repository, "\x00\r\n") || strings.HasPrefix(repository, "-") {
		return "", fmt.Errorf("invalid source repository")
	}
	if strings.Contains(repository, "://") {
		u, err := url.Parse(repository)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return "", fmt.Errorf("source repository must be an HTTPS Git URL without credentials")
		}
		return repository, nil
	}
	if filepath.IsAbs(repository) {
		return filepath.Clean(repository), nil
	}
	if strings.HasPrefix(repository, "./") || strings.HasPrefix(repository, "../") {
		return filepath.Join(projectDir, repository), nil
	}
	return "", fmt.Errorf("source repository must be an HTTPS Git URL or an explicit local path")
}

func readLock(directory string) (lockFile, error) {
	lock := lockFile{Version: 1, Packages: map[string]dependency{}}
	path := filepath.Join(directory, lockName)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return lock, nil
	}
	if err != nil {
		return lockFile{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > lockFileLimit {
		return lockFile{}, fmt.Errorf("invalid package lock file: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return lockFile{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	lock = lockFile{}
	if err = decoder.Decode(&lock); err != nil {
		return lockFile{}, fmt.Errorf("invalid package lock: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF || lock.Version != 1 || lock.Packages == nil || len(lock.Packages) > maxPackages {
		return lockFile{}, fmt.Errorf("invalid package lock structure")
	}
	if err = validateLock(directory, lock); err != nil {
		return lockFile{}, err
	}
	return lock, nil
}

func validateLock(directory string, lock lockFile) error {
	if err := validateVcpkg(lock.Vcpkg); err != nil {
		return err
	}
	count := 0
	return validateLockedDependencies(directory, lock.Packages, 1, &count)
}

func validateLockedDependencies(parent string, packages map[string]dependency, depth int, count *int) error {
	if len(packages) > maxPackages || (len(packages) != 0 && depth > maxPackageDepth) {
		return fmt.Errorf("source package dependency graph exceeds its size or depth limit")
	}
	for name, dep := range packages {
		*count = *count + 1
		selected, ok := parseVersion(dep.Version)
		allowed, rangeErr := parseConstraint(dep.Requirement)
		repository, repositoryErr := childRepository(parent, dep.Repository)
		if !validName(name) || !ok || rangeErr != nil || !allowed.allows(selected) || repositoryErr != nil ||
			!sourcePath(dep.Entry) || !commitID.MatchString(dep.Commit) || !bundle.ValidDigest(dep.Tree) {
			return fmt.Errorf("invalid package lock entry for %q", name)
		}
		if (dep.Manifest == "" && len(dep.Children) != 0) || (dep.Manifest != "" && !bundle.ValidDigest(dep.Manifest)) {
			return fmt.Errorf("invalid lock manifest for source package %q", name)
		}
		if !dep.Compatibility.ValidLock() {
			return fmt.Errorf("invalid compatibility lock for source package %q", name)
		}
		if *count > maxPackageGraph {
			return fmt.Errorf("source package dependency graph exceeds %d entries", maxPackageGraph)
		}
		if err := validateLockedDependencies(repository, dep.Children, depth+1, count); err != nil {
			return err
		}
	}
	return nil
}

func encodeLock(lock lockFile) ([]byte, error) {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, err
	}
	if len(data)+1 > lockFileLimit {
		return nil, fmt.Errorf("source package lock exceeds 1 MiB")
	}
	return append(data, '\n'), nil
}

func writeLock(ctx context.Context, project string, lock lockFile) error {
	data, err := encodeLock(lock)
	if err != nil {
		return err
	}
	return sourceartifact.Write(ctx, LockPath(project), [][]byte{data}, []string{project})
}
