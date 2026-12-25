package buildcli

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
	"slices"
	"time"
)

func applyProject(o *Options, c projectconfig.Config, command string, selected map[string]bool) {
	n := &o.Native
	if command != "doctor" {
		n.Source.PackageProject = c.Path
	}
	checks, _ := koichirochecks.Parse(c.KoichiroChecks) // Project decoding validates the list.
	n.Source.KoichiroChecks |= checks
	n.Source.CPPDefines = append(append([]string(nil), c.CPPDefines...), n.Source.CPPDefines...)
	setPath := func(flag string, destination *string, value *string) {
		if value != nil && !selected[flag] {
			*destination = c.FilePath(*value)
		}
	}
	if n.Source.SourceFile == "" && c.Entry != nil {
		n.Source.SourceFile = c.FilePath(*c.Entry)
	}
	if command == "build" && !n.Object {
		setPath("o", &n.Output, c.Output)
	}
	if command == "package" && c.Package != nil {
		if !selected["c-shared"] {
			o.Package.CShared = c.Package.CShared
		}
		if !selected["library"] && c.Package.Name != nil {
			n.Source.Library = *c.Package.Name
		}
		setPath("o", &n.Output, c.Package.Output)
		setPath("vcpkg-manifest", &o.Package.Manifest, c.Package.VcpkgManifest)
		o.Package.Dependencies = append(append([]string{}, c.Package.Dependencies...), o.Package.Dependencies...)
	}
	setPath("module-root", &n.Source.ModuleRoot, c.ModuleRoot)
	setPath("cpp-bindings", &n.Source.CPPBindings, c.CPPBindings)
	n.Source.CPPHeaders = c.CPPHeaders
	n.Source.CHeaders = slices.Clone(c.CHeaders)
	for i := range n.Source.CHeaders {
		header := &n.Source.CHeaders[i]
		header.Implementation = slices.Clone(header.Implementation)
		for j, path := range header.Implementation {
			header.Implementation[j] = c.FilePath(path)
		}
	}
	for _, item := range []struct {
		flag  string
		dest  *string
		value *string
	}{{"frontend", &n.Source.Frontend, c.Tools.Frontend}, {"koichiro", &n.Koichiro, c.Tools.Koichiro}, {"cxx", &n.CXX, c.Tools.CXX}} {
		if item.value != nil && !selected[item.flag] {
			*item.dest = c.ToolPath(*item.value)
		}
	}
	resolve := func(paths []string) []string {
		result := make([]string, len(paths))
		for i, path := range paths {
			result[i] = c.FilePath(path)
		}
		return result
	}
	n.IncludeDirs = append(resolve(c.IncludeDirs), n.IncludeDirs...)
	n.RuntimeLibraryDirs = resolve(c.RuntimeLibraryDirs)
	n.RPath = c.RPath
	n.LibraryDirs = append(resolve(c.LibraryDirs), n.LibraryDirs...)
	n.Libraries = append(append([]string{}, c.Libraries...), n.Libraries...)
	if c.Optimization != nil && !selected["O"] {
		n.Optimize = *c.Optimization
	}
	if c.BoxSlots != nil && !selected["box-slots"] {
		n.Source.BoxSlots = c.BoxSlots
	}
	if !selected["max-kir-mib"] {
		n.Source.MaxKIRMiB = c.MaxKIRMiB
	}
	if c.BuildTimeout != nil && !selected["timeout"] {
		o.BuildTimeout, _ = time.ParseDuration(*c.BuildTimeout)
	}
	if (command == "run" || command == "test") && c.RunTimeout != nil && !selected["run-timeout"] {
		o.RunTimeout, _ = time.ParseDuration(*c.RunTimeout)
	}
	n.ProtectedInputs = append(n.ProtectedInputs, c.Path, sourcepackages.LockPath(c.Path))
}
