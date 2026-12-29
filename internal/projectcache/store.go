// Package projectcache stores only local, per-project checked objects and
// receipts for executable outputs. Project files cannot select the cache path.
package projectcache

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"os"
	"path/filepath"
	"strings"
)

type Store string

func Open(project string) (Store, error) {
	if project == "" {
		return "", fmt.Errorf("missing project path")
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("cache root must be absolute")
	}
	for _, part := range []string{"pomec", "v1", hash([]byte(project))} {
		base = filepath.Join(base, part)
		if err := os.MkdirAll(base, 0700); err != nil {
			return "", err
		}
		info, err := os.Lstat(base)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return "", fmt.Errorf("expected private cache directory %s", base)
		}
	}
	return Store(base), nil
}
func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (s Store) path(id, suffix string) string {
	return filepath.Join(string(s), hash([]byte(id))+suffix)
}

func (s Store) write(path string, value any) error {
	f, err := os.CreateTemp(string(s), "pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(value)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

type object struct {
	VerifiedKey string
	Digest      string
	Data        []byte
}

func (s Store) objectPath(id, key string) string {
	return s.path(id+"\x00"+key, ".object")
}

func (s Store) Load(id, key string) ([]byte, bool) {
	if s == "" || key == "" {
		return nil, false
	}
	path := s.objectPath(id, key)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 96<<20 {
		return nil, false
	}
	data, err := os.ReadFile(path)
	var v object
	if err != nil || json.Unmarshal(data, &v) != nil || v.VerifiedKey != key || len(v.Data) == 0 || hash(v.Data) != v.Digest {
		return nil, false
	}
	return v.Data, true
}
func (s Store) Save(id, key, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > 64<<20 {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return s.write(s.objectPath(id, key), object{key, hash(data), data})
}

type receipt struct{ Path, Digest string }

func localOutput(project, name string) bool {
	root := filepath.Dir(project)
	rel, err := filepath.Rel(root, name)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return false
	}
	for dir := filepath.Dir(name); dir != root; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

func (s Store) Record(project, name string) error {
	abs, err := filepath.Abs(name)
	if err != nil {
		return err
	}
	if !localOutput(project, abs) {
		return nil
	}
	digest, err := bundle.Digest(abs)
	if err != nil {
		return err
	}
	return s.write(s.path(abs, ".output"), receipt{abs, digest})
}

// Clean never recursively removes a configured output or build directory.
// Only unchanged local executables with matching build receipts are removed.
func (s Store) Clean(project string, cacheOnly bool) (int, error) {
	entries, err := os.ReadDir(string(s))
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		ext := filepath.Ext(e.Name())
		if !bundle.ValidDigest(strings.TrimSuffix(e.Name(), ext)) {
			continue
		}
		file := filepath.Join(string(s), e.Name())
		if ext == ".output" && !cacheOnly {
			var record receipt
			b, err := os.ReadFile(file)
			if err != nil || json.Unmarshal(b, &record) != nil || s.path(record.Path, ext) != file || !localOutput(project, record.Path) {
				continue
			}
			info, err := os.Lstat(record.Path)
			if err == nil {
				if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
					continue
				}
				digest, err := bundle.Digest(record.Path)
				if err != nil || digest != record.Digest {
					continue
				}
				if err = os.Remove(record.Path); err != nil {
					return removed, err
				}
			} else if !os.IsNotExist(err) {
				return removed, err
			}
		} else if ext != ".object" {
			continue
		}
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
