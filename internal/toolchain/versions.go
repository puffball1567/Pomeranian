// Package toolchain installs and selects complete, checked pomec bundles.
package toolchain

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var numeric = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func version(s string) (string, error) {
	v := strings.TrimPrefix(s, "v")
	if len(v) > 64 || !numeric.MatchString(v) {
		return "", fmt.Errorf("expected a compiler version such as v0.3.1, got %q", s)
	}
	return v, nil
}

// Compare decimal components without narrowing them to machine integers.
func compare(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range x {
		if c := cmp.Compare(len(x[i]), len(y[i])); c != 0 {
			return c
		}
		if c := strings.Compare(x[i], y[i]); c != 0 {
			return c
		}
	}
	return 0
}

func (m manager) active() (string, error) {
	target, err := os.Readlink(filepath.Join(m.root, "current"))
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, err := version(target); err != nil || !numeric.MatchString(target) {
		return "", fmt.Errorf("invalid current compiler link")
	}
	return target, nil
}

func (m manager) installed() ([]string, error) {
	entries, err := os.ReadDir(m.root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() && numeric.MatchString(e.Name()) {
			if info, err := os.Lstat(filepath.Join(m.root, e.Name(), "receipt")); err == nil && info.Mode().IsRegular() {
				versions = append(versions, e.Name())
			}
		}
	}
	slices.SortFunc(versions, compare)
	slices.Reverse(versions)
	return versions, nil
}
