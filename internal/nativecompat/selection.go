package nativecompat

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Settings fills gaps in producer metadata without replacing known requirements.
type Settings struct {
	CompilerVersion string `json:"compilerVersion,omitempty"`
	Compiler        string `json:"compiler,omitempty"`
	Stdlib          string `json:"stdlib,omitempty"`
	Libc            string `json:"libc,omitempty"`
	Standard        string `json:"standard,omitempty"`
}

func (s Settings) Validate() error {
	if s == (Settings{}) {
		return fmt.Errorf("empty native compatibility settings")
	}
	if s.Compiler != "" && !slices.Contains([]string{"clang", "gcc", "msvc", "apple-clang", "clang-cl"}, s.Compiler) {
		return fmt.Errorf("invalid compiler family %q", s.Compiler)
	}
	if s.CompilerVersion != "" && !versionName.MatchString(s.CompilerVersion) {
		return fmt.Errorf("invalid compiler version %q", s.CompilerVersion)
	}
	if s.Stdlib != "" && !slices.Contains([]string{"libstdc++", "libc++", "msvc-stl"}, s.Stdlib) {
		return fmt.Errorf("invalid stdlib %q", s.Stdlib)
	}
	if s.Libc != "" && !slices.Contains([]string{"glibc", "musl", "libSystem", "ucrt", "bionic"}, s.Libc) {
		return fmt.Errorf("invalid libc %q", s.Libc)
	}
	if s.Standard != "" && !standardName.MatchString(s.Standard) {
		return fmt.Errorf("invalid standard %q", s.Standard)
	}
	return nil
}

type Selection struct {
	Settings
	Target  string   `json:"target"`
	Missing []string `json:"missing,omitempty"`
}

// Select uses the actual invocations ahead of possible build-script defaults.
// Multiple language modes can be valid across translation units and are kept
// in the observations even when there is no single package-wide standard.
func (d *Declaration) Select(target string, fill Settings) (Selection, error) {
	p, _ := d.Lookup(target, "")
	r := Selection{Target: target, Settings: Settings{Compiler: p.Compiler, Stdlib: p.Stdlib, Libc: p.Libc}}
	var commands []Command
	missing := map[string]bool{}
	if d != nil {
		if d.Build != nil {
			r.Standard = d.Build.Standard
			r.CompilerVersion = d.Build.CompilerVersion
		}
		if d.Database != nil {
			for _, c := range d.Database.Commands {
				if !c.otherTarget(target) {
					commands = append(commands, c)
				}
			}
		}
		if len(commands) == 0 {
			for _, name := range slices.Sorted(maps.Keys(d.Inputs)) {
				input := d.Inputs[name]
				commands = append(commands, input.Commands...)
				for _, field := range input.Missing {
					missing[field] = true
				}
			}
		}
	}
	standards := map[string]bool{}
	for _, c := range commands {
		if c.Compiler == "unknown" {
			missing["compiler"] = true
		} else if c.Compiler != "" {
			if r.Compiler != "" && r.Compiler != c.Compiler && !(r.Compiler == "apple-clang" && c.Compiler == "clang") {
				return r, fmt.Errorf("conflicting compiler families %s and %s for %s", r.Compiler, c.Compiler, target)
			}
			if r.Compiler == "" {
				r.Compiler = c.Compiler
			}
		}
		if err := r.mergeVersion(c.CompilerVersion); err != nil {
			return r, err
		}
		if c.Stdlib != "" {
			if r.Stdlib != "" && r.Stdlib != c.Stdlib {
				return r, fmt.Errorf("conflicting stdlib requirements %s and %s", r.Stdlib, c.Stdlib)
			}
			r.Stdlib = c.Stdlib
		}
		if c.Standard != "" {
			standards[c.Standard] = true
		}
	}
	if len(standards) == 1 && r.Standard == "" {
		for std := range standards {
			r.Standard = std
		}
	}
	if fill != (Settings{}) {
		if err := fill.Validate(); err != nil {
			return r, err
		}
	}
	if err := r.mergeVersion(fill.CompilerVersion); err != nil {
		return r, err
	}
	for _, item := range []struct {
		name  string
		value *string
		hint  string
	}{
		{"compiler", &r.Compiler, fill.Compiler}, {"stdlib", &r.Stdlib, fill.Stdlib}, {"libc", &r.Libc, fill.Libc}, {"standard", &r.Standard, fill.Standard},
	} {
		if item.hint != "" {
			if *item.value != "" && *item.value != item.hint {
				return r, fmt.Errorf("%s %s conflicts with project setting %s", item.name, *item.value, item.hint)
			}
			*item.value = item.hint
		}
		if *item.value != "" {
			delete(missing, item.name)
		}
	}
	if r.Compiler == "" && !missing["compiler"] {
		r.Compiler = "clang"
	}
	r.Missing = slices.Sorted(maps.Keys(missing))
	return r, nil
}

func (r *Selection) mergeVersion(version string) error {
	if version == "" {
		return nil
	}
	if r.CompilerVersion == "" || strings.HasPrefix(version+".", r.CompilerVersion+".") {
		r.CompilerVersion = version
		return nil
	}
	if !strings.HasPrefix(r.CompilerVersion+".", version+".") {
		return fmt.Errorf("conflicting compiler versions %s and %s", r.CompilerVersion, version)
	}
	return nil
}

func (r Selection) Check(name string) error {
	if len(r.Missing) > 0 {
		return fmt.Errorf("%s: unresolved %s for %s. Set native.compatibility[%q] in pomec.json and reinstall", name, strings.Join(r.Missing, ", "), r.Target, name)
	}
	if r.Compiler != "clang" {
		return fmt.Errorf("%s: %s requires %s compatibility; this native build supports clang only", name, r.Target, r.Compiler)
	}
	return nil
}
