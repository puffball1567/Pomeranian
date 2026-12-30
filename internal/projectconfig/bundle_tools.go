package projectconfig

import (
	"fmt"
	"os"
	"path/filepath"
)

const BundleToolsFilename = "pomeranian-tools.json"
const LocalToolsFilename = "pomeranian-tools.local.json"

// FillToolDefaults applies bundle defaults and then local overrides.
// A nil slot preserves an explicit selection. Returned paths are build inputs.
func FillToolDefaults(koichiro, cxx *string) ([]string, error) {
	if koichiro == nil && cxx == nil {
		return nil, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return fillToolDefaults(executable, koichiro, cxx)
}

func fillToolDefaults(executable string, koichiro, cxx *string) ([]string, error) {
	if actual, err := filepath.EvalSymlinks(executable); err == nil {
		executable = actual
	}
	if koichiro != nil {
		*koichiro = "koichiro"
	}
	if cxx != nil {
		*cxx = "clang++"
	}
	var paths []string
	for _, filename := range []string{BundleToolsFilename, LocalToolsFilename} {
		path := filepath.Join(filepath.Dir(executable), filename)
		config, err := Read(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("installed tool settings %s: %w", path, err)
		}
		if koichiro != nil && config.Tools.Koichiro != nil {
			*koichiro = config.ToolPath(*config.Tools.Koichiro)
		}
		if cxx != nil && config.Tools.CXX != nil {
			*cxx = config.ToolPath(*config.Tools.CXX)
		}
		paths = append(paths, config.Path)
	}
	return paths, nil
}
