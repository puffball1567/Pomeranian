package toolchain

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"os"
	"path/filepath"
	"slices"
)

const inventoryFile = ".pomec-installed.json"

type inventory struct {
	Release string            `json:"release"`
	Files   map[string]string `json:"files"`
}

// Snapshot the private staging directory before publishing it. Empty strings
// identify directories, which can only be removed when empty.
func recordInstall(dir, release string) error {
	inv := inventory{Release: release, Files: make(map[string]string)}
	err := filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if e.IsDir() {
			inv.Files[rel] = ""
			return nil
		}
		if !e.Type().IsRegular() || rel == inventoryFile {
			return fmt.Errorf("unexpected installation entry %s", path)
		}
		inv.Files[rel], err = bundle.Digest(path)
		return err
	})
	if err != nil {
		return err
	}
	data, err := json.Marshal(inv)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, inventoryFile), data, 0600)
}

type removal struct {
	files, dirs, kept []string
}

// Only enumerate paths present on disk. Never follow symlinks or use a path
// supplied by a saved inventory to locate a file outside this directory.
func (r *removal) inspect(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("invalid installation directory %s", dir)
	}
	index := filepath.Join(dir, inventoryFile)
	info, err = os.Lstat(index)
	if err != nil || !info.Mode().IsRegular() || info.Size() > bundle.MaxManifestBytes {
		return fmt.Errorf("missing or invalid installation inventory %s", index)
	}
	data, err := os.ReadFile(index)
	if err != nil {
		return err
	}
	var inv inventory
	key := "receipt"
	if isCheckerDirectory(filepath.Base(dir)) {
		key = "koichiro"
	}
	if json.Unmarshal(data, &inv) != nil || inv.Release != filepath.Base(dir) || !bundle.ValidDigest(inv.Files[key]) {
		return fmt.Errorf("invalid installation inventory %s", index)
	}
	var dirs []string
	err = filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || path == dir || path == index {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		want, ok := inv.Files[rel]
		if e.IsDir() {
			if ok && want == "" {
				dirs = append(dirs, path)
				return nil
			}
			r.kept = append(r.kept, path)
			return filepath.SkipDir
		}
		if e.Type().IsRegular() && bundle.ValidDigest(want) {
			got, err := bundle.Digest(path)
			if err != nil {
				return err
			}
			if got == want {
				r.files = append(r.files, path)
				return nil
			}
		}
		r.kept = append(r.kept, path)
		return nil
	})
	if err != nil {
		return err
	}
	slices.Reverse(dirs)
	r.files = append(r.files, index)
	r.dirs = append(r.dirs, dirs...)
	r.dirs = append(r.dirs, dir)
	return nil
}
