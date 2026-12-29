package buildcli

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
)

// Resolve each source once, after the project's prebuild has completed.
// An ambiguous assignment would cause duplicate symbols or conflicting flags.
func (o *Options) prepareCPPSources() error {
	c, n := o.Project, &o.Native
	groups := c.Native.CPP.Libraries
	if len(c.Native.CPP.Sources) == 0 && len(groups) == 0 {
		return nil
	}
	n.CPPSources = nil
	n.CPPLibraries = make(map[string]projectconfig.CPPLibrary)
	owners := make(map[string]string)
	add := func(name string, patterns []string, lib *projectconfig.CPPLibrary) error {
		files, err := c.Expand(patterns, true)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		for _, file := range files {
			switch filepath.Ext(file) {
			case ".cpp", ".cc", ".cxx":
			default:
				return fmt.Errorf("%s expects C++ files: %s", name, file)
			}
			if previous, ok := owners[file]; ok {
				return fmt.Errorf("C++ source %s belongs to both %s and %s", file, previous, name)
			}
			owners[file] = name
			n.CPPSources = append(n.CPPSources, file)
			if lib != nil {
				n.CPPLibraries[file] = *lib
			}
		}
		return nil
	}
	if err := add("native.cpp.sources", c.Native.CPP.Sources, nil); err != nil {
		return err
	}
	for _, lib := range groups {
		if _, err := cppdefine.Parse(slices.Concat(n.Source.CPPDefines, lib.CPPDefines)); err != nil {
			return fmt.Errorf("C++ library %s: %w", lib.Name, err)
		}
		lib.IncludeDirs = slices.Clone(lib.IncludeDirs)
		for i, dir := range lib.IncludeDirs {
			lib.IncludeDirs[i] = c.FilePath(dir)
		}
		if err := add("C++ library "+lib.Name, lib.Sources, &lib); err != nil {
			return err
		}
	}
	n.ProtectedInputs = append(n.ProtectedInputs, n.CPPSources...)
	return nil
}
