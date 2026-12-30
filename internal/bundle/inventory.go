package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Digest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err = io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func ValidPath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.Contains(name, "\\")
}
func ValidDigest(hash string) bool {
	if len(hash) != 64 || hash != strings.ToLower(hash) {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}
func SameDigests(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for name, h := range a {
		if b[name] != h {
			return false
		}
	}
	return true
}

// SourceDigests records compiler/support implementations, independently of the
// source archive's broader inventory of documentation, tests and examples.
func SourceDigests(root string) (map[string]string, error) {
	result := map[string]string{}
	for _, dir := range []string{"frontend/cpp", "internal", "kir", "tools"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, e os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("source symlink is not supported: %s", path)
			}
			if e.IsDir() {
				return nil
			}
			ext := filepath.Ext(path)
			if ext != ".cpp" && ext != ".hpp" && ext != ".go" || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if !e.Type().IsRegular() {
				return fmt.Errorf("source is not a regular file: %s", path)
			}
			name, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			h, err := Digest(path)
			if err != nil {
				return err
			}
			result[filepath.ToSlash(name)] = h
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, name := range []string{
		"go.mod", "go.sum",
		"internal/buildinfo/koichiro-defaults.json",
		"internal/bootstrap/pomeranian-tools.local.example.json",
	} {
		path := filepath.Join(root, name)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) && name != "go.mod" {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("build input is not a regular file: %s", name)
		}
		h, err := Digest(path)
		if err != nil {
			return nil, err
		}
		result[name] = h
	}
	return result, nil
}

// SmokeSourceDigests binds all inputs of the fixed public-command smoke profile.
func SmokeSourceDigests(root string) (map[string]string, error) {
	result := map[string]string{}
	for _, dir := range []string{"examples/quickstart", "examples/native-string-arrays"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, e os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("smoke input symlink is not supported")
			}
			if e.IsDir() {
				return nil
			}
			if !e.Type().IsRegular() {
				return fmt.Errorf("smoke input is not a regular file")
			}
			name, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			h, err := Digest(path)
			if err != nil {
				return err
			}
			result[filepath.ToSlash(name)] = h
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, name := range []string{"scripts/verify-bootstrap.py", "examples/native-build/reference.cpp"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("smoke input is not a regular file: %s", name)
		}
		h, err := Digest(path)
		if err != nil {
			return nil, err
		}
		result[name] = h
	}
	return result, nil
}
