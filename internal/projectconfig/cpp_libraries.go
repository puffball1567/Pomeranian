package projectconfig

import (
	"fmt"
	"slices"

	"github.com/puffball1567/pomeranian/internal/cppdefine"
)

// CPPLibrary is a group of object files linked into the current target.
// Compiler settings are private to the group. No field contains shell commands.
type CPPLibrary struct {
	Name         string   `json:"name"`
	Sources      []string `json:"sources"`
	IncludeDirs  []string `json:"includeDirs,omitempty"`
	CPPDefines   []string `json:"cppDefines,omitempty"`
	Standard     string   `json:"standard,omitempty"`
	Optimization *int     `json:"optimization,omitempty"`
}

func (c Config) validateCPPLibraries() error {
	seen := map[string]bool{}
	for _, lib := range c.Native.CPP.Libraries {
		if !targetName.MatchString(lib.Name) || seen[lib.Name] || len(lib.Sources) == 0 {
			return fmt.Errorf("native.cpp.libraries requires unique names and nonempty sources for %q", lib.Name)
		}
		seen[lib.Name] = true
		if _, err := cppdefine.Parse(slices.Concat(c.CPPDefines, lib.CPPDefines)); err != nil {
			return fmt.Errorf("C++ library %s: %w", lib.Name, err)
		}
		for _, pattern := range lib.Sources {
			if err := validatePattern(pattern); err != nil {
				return fmt.Errorf("C++ library %s: %w", lib.Name, err)
			}
		}
		for _, dir := range lib.IncludeDirs {
			if !validValue(dir) {
				return fmt.Errorf("C++ library %s: invalid include directory", lib.Name)
			}
		}
		switch lib.Standard {
		case "", "c++17", "c++20":
		default:
			return fmt.Errorf("C++ library %s: standard must be c++17 or c++20", lib.Name)
		}
		if lib.Optimization != nil && (*lib.Optimization < 0 || *lib.Optimization > 3) {
			return fmt.Errorf("C++ library %s: optimization must be 0..3", lib.Name)
		}
	}
	return nil
}
