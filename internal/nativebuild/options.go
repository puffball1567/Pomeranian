// Package nativebuild builds a hosted executable after mandatory Koichiro checks.
package nativebuild

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type Options struct {
	store              *buildStore
	RuntimeLibraryDirs []string
	RPath              bool
	CPPSources         []string
	CPPLibraries       map[string]projectconfig.CPPLibrary
	Cache              bool
	Jobs               int

	Source          sourcecompiler.Options
	Object          bool
	Output          string
	Koichiro        string
	CXX             string
	Optimize        int
	IncludeDirs     []string
	LibraryDirs     []string
	Libraries       []string
	ProtectedInputs []string
}

var libraryName = regexp.MustCompile(`^[A-Za-z0-9_+.-]+$`)

func (o *Options) prepare(build, assembly bool) error {
	if o.Jobs < 0 {
		return fmt.Errorf("native jobs must be nonnegative")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("native build currently requires Linux x86_64; use source generation for other targets")
	}
	if (build && o.Output == "") || o.Source.SourceFile == "" || o.Koichiro == "" {
		return fmt.Errorf("native commands require a source filename and -koichiro or KIR_KOICHIRO; build also requires -o")
	}
	if !build && !assembly && o.Output != "" {
		return fmt.Errorf("check does not accept an output executable")
	}
	if o.Optimize < 0 || o.Optimize > 3 {
		return fmt.Errorf("-O must be 0, 1, 2 or 3")
	}
	link := build && !o.Object
	if (o.Source.Emit != "" && o.Source.Emit != "cpp") || (link && o.Source.Library != "") ||
		o.Source.Header || o.Source.CABIHeader || (o.Source.Freestanding && !o.Object && !assembly) ||
		o.Source.PointerBits != 0 || o.Source.DataModel != "" {
		return fmt.Errorf("native commands require implementation source and the host data model; linking requires a hosted executable")
	}
	o.Source.Emit = "cpp"
	if !assembly {
		o.Source.Executable = o.Source.Library == "" && !o.Source.Freestanding
	}
	if err := o.prepareCompiler(); err != nil {
		return err
	}
	for _, tool := range []*string{&o.Source.Frontend, &o.Koichiro, &o.CXX} {
		path, err := exec.LookPath(*tool)
		if err != nil {
			return fmt.Errorf("native build tool: %w", err)
		}
		*tool, err = filepath.Abs(path)
		if err != nil {
			return err
		}
	}
	for _, path := range []*string{&o.Source.SourceFile, &o.Source.CPPBindings, &o.Source.MMIOMap, &o.Source.ModuleRoot, &o.Output} {
		if *path != "" {
			absolute, err := filepath.Abs(*path)
			if err != nil {
				return err
			}
			*path = absolute
		}
	}
	var err error
	if o.IncludeDirs, err = absoluteDirs(o.IncludeDirs); err != nil {
		return err
	}
	if link {
		if o.RuntimeLibraryDirs, err = absoluteDirs(o.RuntimeLibraryDirs); err != nil {
			return err
		}
		for _, dir := range o.RuntimeLibraryDirs {
			if strings.ContainsAny(dir, ":$") {
				return fmt.Errorf("invalid runtime library directory %q", dir)
			}
		}
		if o.LibraryDirs, err = absoluteDirs(o.LibraryDirs); err != nil {
			return err
		}
	}
	for _, name := range o.Libraries {
		if !libraryName.MatchString(name) {
			return fmt.Errorf("invalid native library name %q", name)
		}
	}
	o.Source.Koichiro = o.Koichiro
	o.Source.CPPClang = o.CXX
	if len(o.Source.CPPHeaders) != 0 || len(o.Source.CHeaders) != 0 {
		o.Source.KoichiroIncludeDirs = o.IncludeDirs
	}
	return o.Source.Validate()
}

func absoluteDirs(paths []string) ([]string, error) {
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		if path == "" {
			return nil, fmt.Errorf("native search directory cannot be empty")
		}
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(absolute)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("native search directory is unavailable: %s", path)
		}
		result = append(result, absolute)
	}
	return result, nil
}
