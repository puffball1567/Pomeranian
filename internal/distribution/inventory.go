package distribution

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const maxFiles = 20000
const maxSourceBytes = 256 << 20

var sourceRoots = []string{"frontend", "internal", "kir", "tools", "testsupport", "integration", "examples", "docs", "scripts", ".github"}
var rootFiles = []string{"README.md", "CONTRIBUTING.md", "CHANGELOG.md", "go.mod", "go.sum", ".gitignore", "LICENSE", "LICENSE.md", "NOTICE", "THIRD_PARTY_NOTICES.md"}
var extensions = map[string]bool{".go": true, ".md": true, ".cpp": true, ".hpp": true, ".h": true, ".c": true, ".nim": true, ".json": true, ".pome": true, ".kirsrc": true, ".km": true, ".mod": true, ".sum": true, ".py": true, ".yml": true, ".yaml": true, ".txt": true, ".cmake": true, ".toml": true, ".sh": true, ".ld": true, ".s": true}

type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Mode   int64  `json:"mode"`
}

func capture(ctx context.Context, root string) ([]File, error) {
	var files []File
	var total int64
	add := func(path string, info fs.FileInfo) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if !bundle.ValidPath(name) || !info.Mode().IsRegular() {
			return fmt.Errorf("candidate requires regular relative source files: %s", name)
		}
		if len(files) >= maxFiles || info.Size() > maxSourceBytes-total {
			return fmt.Errorf("source snapshot exceeds size/file budget")
		}
		hash, err := bundle.Digest(path)
		if err != nil {
			return err
		}
		mode := int64(0644)
		if info.Mode()&0111 != 0 {
			mode = 0755
		}
		files = append(files, File{Path: name, SHA256: hash, Size: info.Size(), Mode: mode})
		total += info.Size()
		return nil
	}
	for _, name := range rootFiles {
		path := filepath.Join(root, name)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err = add(path, info); err != nil {
			return nil, err
		}
	}
	for _, name := range sourceRoots {
		base := filepath.Join(root, name)
		if _, err := os.Lstat(base); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		err := filepath.WalkDir(base, func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("candidate source symlink: %s", path)
			}
			if path != base && strings.HasPrefix(e.Name(), ".") {
				return fmt.Errorf("hidden source entry is outside the candidate profile: %s", path)
			}
			if e.IsDir() {
				return nil
			}
			if !extensions[filepath.Ext(path)] && e.Name() != "Makefile" && e.Name() != "LICENSE" && e.Name() != "NOTICE" {
				return fmt.Errorf("unsupported candidate source file: %s", path)
			}
			info, err := e.Info()
			if err != nil {
				return err
			}
			return add(path, info)
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	if len(files) == 0 {
		return nil, fmt.Errorf("empty source snapshot")
	}
	return files, nil
}
func sameFiles(a, b []File) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func treeDigest(files []File) string {
	h := sha256.New()
	for _, f := range files {
		h.Write([]byte(f.Path + "\x00" + f.SHA256 + "\x00" + strconv.FormatInt(f.Mode, 8) + "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))
}
