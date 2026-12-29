package nativecompat

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Build files are inspected as text only. Keep this list in sync with the
// regular files retained in Git snapshots.
var buildFiles = []string{"CMakeLists.txt", "GNUmakefile", "makefile", "Makefile", "build.sh"}

func IsBuildFile(name string) bool {
	for _, file := range buildFiles {
		if file == name {
			return true
		}
	}
	return false
}

type BuildInput struct {
	SHA256   string    `json:"sha256"`
	System   string    `json:"system"`
	Commands []Command `json:"commands,omitempty"`
	Missing  []string  `json:"missing,omitempty"`
	Shared   *bool     `json:"shared,omitempty"`
}

// ReadPackage inspects only dependency roots. A project's own Makefile can
// contain unrelated tools and is not a request to change its compiler.
func ReadPackage(root string) (*Declaration, error) {
	d, err := Read(root)
	if err != nil {
		return nil, err
	}
	for _, name := range buildFiles {
		data, err := optionalFile(root, name, 1<<20)
		if err != nil {
			return nil, err
		}
		if data == nil {
			continue
		}
		if !utf8.Valid(data) || strings.IndexByte(string(data), 0) >= 0 {
			return nil, fmt.Errorf("%s: expected UTF-8 build file", name)
		}
		var input BuildInput
		switch name {
		case "CMakeLists.txt":
			input.System = "cmake"
			input.scanCMake(string(data))
		case "build.sh":
			input.System = "shell"
			input.scanScript(string(data))
		default:
			input.System = "make"
			input.scanScript(string(data))
		}
		input.SHA256 = digest(data)
		if d == nil {
			d = &Declaration{}
		}
		if d.Inputs == nil {
			d.Inputs = map[string]BuildInput{}
		}
		d.Inputs[name] = input
	}
	return d, nil
}

func (b *BuildInput) missing(field string) {
	for _, value := range b.Missing {
		if value == field {
			return
		}
	}
	b.Missing = append(b.Missing, field)
}

func (b *BuildInput) record(c Command) {
	if c.Compiler == "unknown" {
		b.missing("compiler")
		c.Compiler = ""
	}
	if c == (Command{}) {
		return
	}
	for _, prev := range b.Commands {
		if prev == c {
			return
		}
	}
	if len(b.Commands) >= 128 {
		b.missing("compiler")
		return
	}
	b.Commands = append(b.Commands, c)
}

func (b *BuildInput) flags(args []string) {
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, "-std="), strings.HasPrefix(arg, "/std:"):
			if standardName.MatchString(arg[5:]) {
				b.record(Command{Standard: arg[5:]})
			} else {
				b.missing("standard")
			}
		case strings.HasPrefix(arg, "-stdlib="):
			name := strings.TrimPrefix(arg, "-stdlib=")
			if name == "libc++" || name == "libstdc++" {
				b.record(Command{Stdlib: name})
			} else {
				b.missing("stdlib")
			}
		}
	}
}

func (b *BuildInput) compiler(args []string) {
	for len(args) > 0 {
		switch driverBase(args[0]) {
		case "ccache", "distcc", "sccache":
			args = args[1:]
			continue
		}
		name, version := Driver(args[0])
		b.record(Command{Compiler: name, CompilerVersion: version})
		b.flags(args[1:])
		return
	}
	b.missing("compiler")
}

// A declaration in a conditional branch is not an effective build setting.
func (b *BuildInput) conditional(branch BuildInput) {
	for _, field := range branch.Missing {
		b.missing(field)
	}
	for _, c := range branch.Commands {
		if c.Compiler != "" {
			b.missing("compiler")
		}
		if c.Standard != "" {
			b.missing("standard")
		}
		if c.Stdlib != "" {
			b.missing("stdlib")
		}
	}
}
