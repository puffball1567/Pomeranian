package buildcli

import (
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"

	"path/filepath"

	"slices"
	"strings"
)

type workflow struct {
	example, filter                            string
	all, release, allowScripts, cache, noCache bool
	overrideBindings                           bool
	Env                                        map[string]string
}
type Selection struct {
	Name, Skip string
	Target     projectconfig.Target
}

func (w *workflow) flags(f *flag.FlagSet, command string) {
	if command == "build" || command == "run" || command == "check" || command == "emit" || command == "deps" {
		f.StringVar(&w.example, "example", "", "select a project example by name")
	}
	if command == "build" {
		f.BoolVar(&w.all, "all-examples", false, "build all project examples")
	}
	if command == "test" {
		f.StringVar(&w.filter, "filter", "", "test name or path substring")
	}
	if command == "build" || command == "test" || command == "run" {
		f.BoolVar(&w.release, "release", false, "optimize at level 3 unless -O is given")
		f.BoolVar(&w.cache, "cache", false, "reuse checked project objects and discover ./pomec.json when -project is omitted")
		f.BoolVar(&w.noCache, "no-cache", false, "disable checked object reuse")
		f.BoolVar(&w.allowScripts, "allow-scripts", false, "trust this project's prebuild shell commands for this invocation")
	}
}

func (o *Options) resolve(command, project string, sources []string, selected map[string]bool) error {
	if selected["example"] && o.example == "" {
		return fmt.Errorf("--example requires a name")
	}
	if (o.example != "" || o.all) && (len(sources) > 0 || o.Native.Object) || o.all && (o.example != "" || selected["o"]) {
		return fmt.Errorf("select one of an explicit source, --example or --all-examples; examples cannot use -c and --all-examples cannot use -o")
	}
	if o.noCache && o.cache {
		return fmt.Errorf("--cache conflicts with --no-cache")
	}
	explicit := project != ""
	if !explicit && (len(sources) == 0 || o.cache) {
		var err error
		project, err = projectconfig.Discover()
		if err != nil {
			return err
		}
	}
	if project == "" && (o.example != "" || o.all || o.cache || o.allowScripts) {
		return fmt.Errorf("project option requires pomec.json or -project")
	}
	if project != "" {
		c, err := projectconfig.Read(project)
		if err != nil {
			return fmt.Errorf("project: %w", err)
		}
		if !explicit && c.Tools != (projectconfig.Tools{}) {
			return fmt.Errorf("project selects tools: review them and pass -project pomec.json explicitly")
		}
		o.Project = c
		o.overrideBindings = selected["cpp-bindings"]
		if o.example != "" {
			t, ok := c.Examples[o.example]
			if !ok {
				return fmt.Errorf("unknown example %q", o.example)
			}
			if t.Output == "" {
				t.Output = filepath.Join("build", "examples", o.example)
			}
			c = c.WithTarget(t)
			o.Env = t.Env
		}
		if o.all {
			outputs := map[string]bool{}
			for name, t := range c.Examples {
				if t.Output == "" {
					t.Output = filepath.Join("build", "examples", name)
				}
				output := c.FilePath(t.Output)
				if outputs[output] {
					return fmt.Errorf("duplicate example output %s", output)
				}
				outputs[output] = true
				o.Targets = append(o.Targets, Selection{Name: name, Target: t})
			}
			if len(o.Targets) == 0 {
				return fmt.Errorf("project has no examples")
			}
			sortSelections(o.Targets)
			o.Native.Source.SourceFile = c.FilePath(o.Targets[0].Target.Entry)
		}
		applyProject(o, c, command, selected)
		if command == "build" && !explicit && !selected["o"] && !o.Native.Object && o.Native.Output == "" && o.Native.Source.SourceFile != "" {
			o.Native.Output = c.FilePath(filepath.Join("build", strings.TrimSuffix(filepath.Base(o.Native.Source.SourceFile), filepath.Ext(o.Native.Source.SourceFile))))
		}
		if command == "build" || command == "run" || command == "test" {
			if len(c.Scripts.Prebuild) > 0 && !o.allowScripts {
				return fmt.Errorf("project declares prebuild commands: review %s and pass --allow-scripts", project)
			}
			o.Native.Cache = (c.Cache || o.cache) && !o.noCache
			if o.Native.Object && (len(c.Native.CPP.Sources) > 0 || len(c.Native.CPP.Libraries) > 0 || o.cache) {
				return fmt.Errorf("-c cannot link project C++ sources or use --cache")
			}
		}
	}
	if o.release && !selected["O"] {
		o.Native.Optimize = 3
	}
	if command == "test" {
		return o.selectTests(sources)
	}
	return nil
}

// ForSelection keeps CLI link inputs after the common and target libraries.
func (o Options) ForSelection(s Selection) Options {
	n := &o.Native
	t := s.Target
	c := o.Project
	n.Source.SourceFile = t.Entry
	if o.all {
		n.Source.SourceFile = c.FilePath(t.Entry)
		n.Output = c.FilePath(t.Output)
	}
	o.Env = t.Env
	dirs := func(base, extra []string, count int) []string {
		paths := slices.Clone(base[:count])
		for _, p := range extra {
			paths = append(paths, c.FilePath(p))
		}
		return append(paths, base[count:]...)
	}
	n.IncludeDirs = dirs(n.IncludeDirs, t.IncludeDirs, len(c.IncludeDirs))
	n.Source.KoichiroIncludeDirs = n.IncludeDirs
	n.LibraryDirs = dirs(n.LibraryDirs, t.LibraryDirs, len(c.LibraryDirs))
	n.RuntimeLibraryDirs = dirs(n.RuntimeLibraryDirs, t.RuntimeLibraryDirs, len(c.RuntimeLibraryDirs))
	n.Libraries = slices.Insert(slices.Clone(n.Libraries), len(c.Libraries), t.Libraries...)
	return o
}
