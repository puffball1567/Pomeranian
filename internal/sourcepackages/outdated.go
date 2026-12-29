package sourcepackages

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// VersionStatus compares tags only. A build preview still needs to read
// the proposed release's manifest and native compatibility metadata.
type VersionStatus struct {
	Name        string `json:"name"`
	Current     string `json:"current"`
	Requirement string `json:"requirement"`
	Wanted      string `json:"wanted"`
	Latest      string `json:"latest"`
	Action      string `json:"action"`
}

func Outdated(ctx context.Context, project string, names []string, all bool) ([]VersionStatus, error) {
	root, err := filepath.Abs(filepath.Dir(project))
	if err != nil {
		return nil, err
	}
	lock, err := readLock(root)
	if err != nil {
		return nil, err
	}
	selected := lock.Packages
	if len(names) > 0 {
		selected = make(map[string]dependency, len(names))
		for _, name := range names {
			d, ok := lock.Packages[name]
			if !ok {
				return nil, fmt.Errorf("source package is not installed: %s", name)
			}
			selected[name] = d
		}
	}
	stable, _ := parseConstraint("*")
	index := make(releaseIndex)
	rows := []VersionStatus{}
	var visit func(string, string, map[string]dependency) error
	visit = func(parent, prefix string, packages map[string]dependency) error {
		for _, key := range slices.Sorted(maps.Keys(packages)) {
			if err := ctx.Err(); err != nil {
				return err
			}
			name, d := prefix+key, packages[key]
			repository, err := childRepository(parent, d.Repository)
			if err != nil {
				return fmt.Errorf("source package %s: %w", name, err)
			}
			releases, err := index.list(ctx, repository)
			if err != nil {
				return fmt.Errorf("source package %s: %w", name, err)
			}
			// readLock has validated the version and constraint on every edge.
			allowed, _ := parseConstraint(d.Requirement)
			current, _ := parseVersion(d.Version)
			wanted, latest := bestMatch(releases, allowed), bestMatch(releases, stable)
			row := VersionStatus{
				Name: name, Current: d.Version, Requirement: d.Requirement,
				Wanted: strings.TrimPrefix(wanted.tag, "v"), Latest: strings.TrimPrefix(latest.tag, "v"),
				Action: "current",
			}
			switch {
			case wanted.tag == "":
				row.Action = "no-match"
			case wanted.version.compare(current) > 0:
				row.Action = "update"
			case latest.tag != "" && latest.version.compare(current) > 0:
				row.Action = "upgrade"
				if prefix != "" {
					row.Action = "parent"
				}
			}
			if all || row.Action != "current" {
				rows = append(rows, row)
			}
			if all {
				if err := visit(repository, name+"/", d.Children); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(root, "", selected); err != nil {
		return nil, err
	}
	return rows, nil
}
