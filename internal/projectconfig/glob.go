package projectconfig

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

func validatePattern(pattern string) error {
	if !validValue(pattern) || !fs.ValidPath(pattern) || strings.Contains(pattern, "\\") || !filepath.IsLocal(pattern) {
		return fmt.Errorf("invalid project pattern %q", pattern)
	}
	for _, part := range strings.Split(pattern, "/") {
		if _, err := path.Match(part, ""); err != nil {
			return fmt.Errorf("invalid pattern %q: %w", pattern, err)
		}
	}
	return nil
}

// Expand resolves slash-separated local patterns in deterministic order.
// A complete ** component matches any number of subdirectories.
func (c Config) Expand(patterns []string, required bool) ([]string, error) {
	files := map[string]bool{}
	root := os.DirFS(filepath.Dir(c.Path))
	for _, pattern := range patterns {
		if err := validatePattern(pattern); err != nil {
			return nil, err
		}
		parts := strings.Split(pattern, "/")
		found := false
		visited := map[string]bool{}
		var visit func(string, int) error
		visit = func(dir string, i int) error {
			k := fmt.Sprintf("%d:%s", i, dir)
			if visited[k] {
				return nil
			}
			visited[k] = true
			all := parts[i] == "**"
			last := i == len(parts)-1
			if all && !last {
				if err := visit(dir, i+1); err != nil {
					return err
				}
			}
			entries, err := fs.ReadDir(root, dir)
			if err != nil {
				return err
			}
			for _, e := range entries {
				// Another target may be staging generated sources below the project root.
				if e.IsDir() && strings.HasPrefix(e.Name(), ".pomec-build-") {
					continue
				}
				match, _ := path.Match(parts[i], e.Name())
				if !match {
					continue
				}
				name := path.Join(dir, e.Name())
				if e.IsDir() {
					if all || !last {
						next := i
						if !all {
							next++
						}
						if err := visit(name, next); err != nil {
							return err
						}
					}
				} else if last && e.Type().IsRegular() {
					files[c.FilePath(name)] = true
					found = true
				}
			}
			return nil
		}
		if err := visit(".", 0); err != nil {
			return nil, err
		}
		if required && !found {
			return nil, fmt.Errorf("project pattern %q matched no files", pattern)
		}
	}
	var result []string
	for name := range files {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}
