package buildcli

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func sortSelections(items []Selection) {
	slices.SortFunc(items, func(a, b Selection) int { return strings.Compare(a.Name, b.Name) })
}

func (o *Options) selectTests(sources []string) error {
	c := o.Project
	if len(sources) > 0 {
		for _, s := range sources {
			o.Targets = append(o.Targets, Selection{Name: s, Target: projectconfig.Target{Entry: s}})
		}
	} else if c.Path != "" {
		configured := c.Tests
		if configured == nil {
			configured = &projectconfig.Tests{Include: []string{"tests/**/*.pome"}}
		}
		seen := map[string]bool{}
		for name, t := range configured.Cases {
			s := Selection{Name: name, Target: t.Target}
			s.Target.Entry = c.FilePath(t.Entry)
			seen[s.Target.Entry] = true
			if len(t.Platforms) > 0 && !slices.Contains(t.Platforms, runtime.GOOS) && !slices.Contains(t.Platforms, runtime.GOOS+"-"+runtime.GOARCH) {
				s.Skip = "platform"
			}
			for _, key := range t.RequiresEnv {
				if os.Getenv(key) == "" {
					s.Skip = "requires " + key
					break
				}
			}
			o.Targets = append(o.Targets, s)
		}
		files, err := c.Expand(configured.Include, false)
		if err != nil {
			return err
		}
		for _, s := range files {
			if !seen[s] {
				rel, _ := filepath.Rel(filepath.Dir(c.Path), s)
				o.Targets = append(o.Targets, Selection{Name: filepath.ToSlash(rel), Target: projectconfig.Target{Entry: s}})
			}
		}
		sortSelections(o.Targets)
		if c.Tests != nil && len(o.Targets) == 0 {
			return fmt.Errorf("no tests matched the project configuration")
		}
	}
	if len(o.Targets) == 0 && o.Native.Source.SourceFile != "" {
		s := o.Native.Source.SourceFile
		o.Targets = []Selection{{Name: filepath.Base(s), Target: projectconfig.Target{Entry: s}}}
	}
	if o.filter != "" {
		o.Targets = slices.DeleteFunc(o.Targets, func(s Selection) bool {
			return !strings.Contains(s.Name, o.filter) && !strings.Contains(filepath.Base(s.Target.Entry), o.filter)
		})
		if len(o.Targets) == 0 {
			return fmt.Errorf("no tests matched --filter %q", o.filter)
		}
	}
	for _, s := range o.Targets {
		o.TestSources = append(o.TestSources, s.Target.Entry)
	}
	if len(o.TestSources) > 0 {
		o.Native.Source.SourceFile = o.TestSources[0]
	}
	return nil
}
