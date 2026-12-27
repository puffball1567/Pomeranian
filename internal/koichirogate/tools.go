package koichirogate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Companion finds the C/C++ frontend using Koichiro's sibling-first lookup.
// An empty path permits legacy single-executable checkers.
func Companion(checker string) (string, error) {
	name := "koichiro-c"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path, err := filepath.EvalSymlinks(checker)
	if err != nil {
		return "", err
	}
	beside := filepath.Join(filepath.Dir(path), name)
	if info, err := os.Stat(beside); err == nil && !info.IsDir() {
		return beside, nil
	}
	path, err = exec.LookPath(name)
	if errors.Is(err, exec.ErrNotFound) {
		return "", nil
	}
	return path, err
}
