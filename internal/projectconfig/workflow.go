package projectconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

type Target struct {
	Entry              string            `json:"entry"`
	Output             string            `json:"output,omitempty"`
	Libraries          []string          `json:"libraries,omitempty"`
	LibraryDirs        []string          `json:"libraryDirs,omitempty"`
	RuntimeLibraryDirs []string          `json:"runtimeLibraryDirs,omitempty"`
	IncludeDirs        []string          `json:"includeDirs,omitempty"`
	Env                map[string]string `json:"env,omitempty"`
}

type TestCase struct {
	Target
	Platforms   []string `json:"platforms,omitempty"`
	RequiresEnv []string `json:"requiresEnv,omitempty"`
}
type Tests struct {
	Include []string            `json:"include,omitempty"`
	Cases   map[string]TestCase `json:"cases,omitempty"`
}
type Scripts struct {
	Prebuild []string `json:"prebuild,omitempty"`
}
type Native struct {
	Compatibility map[string]nativecompat.Settings `json:"compatibility,omitempty"`
	CPP           struct {
		Sources   []string     `json:"sources,omitempty"`
		Libraries []CPPLibrary `json:"libraries,omitempty"`
	} `json:"cpp,omitempty"`
	Bindings *struct {
		Plan string `json:"plan"`
	} `json:"bindings,omitempty"`
}

var targetName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func validValue(s string) bool { return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) }

func validateTarget(name string, t Target) error {
	if !targetName.MatchString(name) || !validValue(t.Entry) {
		return fmt.Errorf("invalid project target name or entry %q", name)
	}
	if t.Output != "" && !validValue(t.Output) {
		return fmt.Errorf("invalid output for %s", name)
	}
	for _, list := range [][]string{t.Libraries, t.LibraryDirs, t.RuntimeLibraryDirs, t.IncludeDirs} {
		for _, s := range list {
			if !validValue(s) {
				return fmt.Errorf("invalid library or directory for %s", name)
			}
		}
	}
	for k, v := range t.Env {
		if !envName.MatchString(k) || strings.ContainsRune(v, 0) {
			return fmt.Errorf("invalid environment variable %q", k)
		}
	}
	return nil
}

func (c Config) validateWorkflow() error {
	for name, t := range c.Examples {
		if err := validateTarget(name, t); err != nil {
			return err
		}
	}
	if c.Tests != nil {
		for name, t := range c.Tests.Cases {
			if err := validateTarget(name, t.Target); err != nil {
				return err
			}
			if t.Output != "" {
				return fmt.Errorf("test %s cannot set output", name)
			}
			for _, key := range t.RequiresEnv {
				if !envName.MatchString(key) {
					return fmt.Errorf("invalid required variable %q", key)
				}
			}
			for _, platform := range t.Platforms {
				if !targetName.MatchString(platform) {
					return fmt.Errorf("invalid platform %q", platform)
				}
			}
		}
		for _, pattern := range c.Tests.Include {
			if err := validatePattern(pattern); err != nil {
				return err
			}
		}
	}
	for name, settings := range c.Native.Compatibility {
		if !validValue(name) {
			return fmt.Errorf("empty native compatibility dependency name")
		}
		if err := settings.Validate(); err != nil {
			return fmt.Errorf("native.compatibility[%q]: %w", name, err)
		}
	}
	if err := c.validateCPPLibraries(); err != nil {
		return err
	}
	for _, pattern := range c.Native.CPP.Sources {
		if err := validatePattern(pattern); err != nil {
			return err
		}
	}
	if b := c.Native.Bindings; b != nil && (!validValue(b.Plan) || c.CPPBindings != nil) {
		return fmt.Errorf("native.bindings requires plan and cannot be combined with cppBindings")
	}
	for _, list := range [][]string{c.RuntimeLibraryDirs, c.Scripts.Prebuild} {
		for _, s := range list {
			if !validValue(s) {
				return fmt.Errorf("empty or invalid runtime directory or prebuild command")
			}
		}
	}
	return nil
}

// Discover only examines the working directory. Parent projects never supply
// tools or scripts to an unrelated nested checkout.
func Discover() (string, error) {
	const file = "pomec.json"
	if _, err := os.Lstat(file); os.IsNotExist(err) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return filepath.Abs(file)
}

func (c Config) WithTarget(t Target) Config {
	c.Entry = &t.Entry
	if t.Output != "" {
		c.Output = &t.Output
	} else {
		c.Output = nil
	}
	c.LibraryDirs = append(append([]string{}, c.LibraryDirs...), t.LibraryDirs...)
	c.Libraries = append(append([]string{}, c.Libraries...), t.Libraries...)
	c.RuntimeLibraryDirs = append(append([]string{}, c.RuntimeLibraryDirs...), t.RuntimeLibraryDirs...)
	c.IncludeDirs = append(append([]string{}, c.IncludeDirs...), t.IncludeDirs...)
	return c
}
