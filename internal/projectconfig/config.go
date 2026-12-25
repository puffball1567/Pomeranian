// Package projectconfig reads versioned native-project settings.
package projectconfig

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"time"
)

type Tools struct {
	Frontend *string `json:"frontend,omitempty"`
	Koichiro *string `json:"koichiro,omitempty"`
	CXX      *string `json:"cxx,omitempty"`
}

type Package struct {
	CShared       bool     `json:"cShared,omitempty"`
	Name          *string  `json:"name,omitempty"`
	Output        *string  `json:"output,omitempty"`
	VcpkgManifest *string  `json:"vcpkgManifest,omitempty"`
	Dependencies  []string `json:"dependencies,omitempty"`
}

type Config struct {
	Examples           map[string]Target             `json:"examples,omitempty"`
	Tests              *Tests                        `json:"tests,omitempty"`
	Scripts            Scripts                       `json:"scripts,omitempty"`
	Native             Native                        `json:"native,omitempty"`
	Cache              bool                          `json:"cache,omitempty"`
	RPath              bool                          `json:"rpath,omitempty"`
	RuntimeLibraryDirs []string                      `json:"runtimeLibraryDirs,omitempty"`
	Version            int                           `json:"version"`
	Target             *string                       `json:"target,omitempty"`
	Entry              *string                       `json:"entry,omitempty"`
	Output             *string                       `json:"output,omitempty"`
	ModuleRoot         *string                       `json:"moduleRoot,omitempty"`
	CPPBindings        *string                       `json:"cppBindings,omitempty"`
	CPPHeaders         []cppbindings.AutomaticHeader `json:"cppHeaders,omitempty"`
	CHeaders           []cppbindings.CHeader         `json:"cHeaders,omitempty"`
	CPPDefines         []string                      `json:"cppDefines,omitempty"`
	KoichiroChecks     []string                      `json:"koichiroChecks,omitempty"`
	IncludeDirs        []string                      `json:"includeDirs,omitempty"`
	LibraryDirs        []string                      `json:"libraryDirs,omitempty"`
	Libraries          []string                      `json:"libraries,omitempty"`
	Optimization       *int                          `json:"optimization,omitempty"`
	BoxSlots           *uint32                       `json:"boxSlots,omitempty"`
	MaxKIRMiB          int                           `json:"maxKirMiB,omitempty"`
	BuildTimeout       *string                       `json:"buildTimeout,omitempty"`
	RunTimeout         *string                       `json:"runTimeout,omitempty"`
	SourceRegistry     *string                       `json:"sourceRegistry,omitempty"`
	Tools              Tools                         `json:"tools,omitempty"`
	Package            *Package                      `json:"package,omitempty"`
	Path               string                        `json:"-"`
}

func (c Config) validate() error {
	if c.Version != 1 {
		return fmt.Errorf("project version must be 1")
	}
	if c.Target != nil && *c.Target != "linux-x86_64" {
		return fmt.Errorf("unsupported project target %q; native projects currently support linux-x86_64", *c.Target)
	}
	if _, err := koichirochecks.Parse(c.KoichiroChecks); err != nil {
		return err
	}
	if _, err := cppdefine.Parse(c.CPPDefines); err != nil {
		return err
	}
	if err := cppbindings.ValidateAutomaticHeaders(c.CPPHeaders); err != nil {
		return err
	}
	if err := cppbindings.ValidateCHeaders(c.CHeaders); err != nil {
		return err
	}
	for _, value := range []*string{c.Entry, c.Output, c.ModuleRoot, c.CPPBindings, c.SourceRegistry, c.Tools.Frontend, c.Tools.Koichiro, c.Tools.CXX} {
		if value != nil && (strings.TrimSpace(*value) == "" || strings.ContainsRune(*value, 0)) {
			return fmt.Errorf("project paths/tool names must be nonempty and contain no NUL")
		}
	}
	if c.Package != nil {
		for _, value := range []*string{c.Package.Name, c.Package.Output, c.Package.VcpkgManifest} {
			if value != nil && (strings.TrimSpace(*value) == "" || strings.ContainsRune(*value, 0)) {
				return fmt.Errorf("package names and paths must be nonempty and contain no NUL")
			}
		}
	}
	for _, values := range [][]string{c.IncludeDirs, c.LibraryDirs, c.Libraries} {
		for _, value := range values {
			if strings.TrimSpace(value) == "" || strings.ContainsRune(value, 0) {
				return fmt.Errorf("project search directories/library names must be nonempty and contain no NUL")
			}
		}
	}
	if c.Optimization != nil && (*c.Optimization < 0 || *c.Optimization > 3) {
		return fmt.Errorf("project optimization must be 0, 1, 2 or 3")
	}
	if c.BoxSlots != nil && *c.BoxSlots > 4096 {
		return fmt.Errorf("project boxSlots must be 0..4096")
	}
	if !kir.ValidFrontendKIRLimit(c.MaxKIRMiB) {
		return fmt.Errorf("project maxKirMiB must be 0..%d", kir.FrontendKIRMaxMiB)
	}
	for _, item := range []struct {
		name  string
		value *string
		zero  bool
	}{{"buildTimeout", c.BuildTimeout, false}, {"runTimeout", c.RunTimeout, true}} {
		if item.value == nil {
			continue
		}
		duration, err := time.ParseDuration(*item.value)
		if err != nil || duration < 0 || (!item.zero && duration == 0) {
			return fmt.Errorf("invalid project %s duration", item.name)
		}
	}
	return c.validateWorkflow()
}

// FilePath resolves file/directory values relative to the selected config.
func (c Config) FilePath(value string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Join(filepath.Dir(c.Path), value)
}

// ToolPath keeps bare command names on PATH; explicit paths are config-relative.
func (c Config) ToolPath(value string) string {
	if strings.ContainsAny(value, `/\`) || filepath.IsAbs(value) {
		return c.FilePath(value)
	}
	return value
}
