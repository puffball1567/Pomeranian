package sourcepackages

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

type Options struct {
	DryRun, RequireHosted            bool
	Compatibility                    settingsMap
	Project, Action, Entry, Registry string
	Arguments                        []string
}

type packageOperation struct {
	resolve, saveCaret bool
}

// Manage publishes the lock only after every selected snapshot is available.
func Manage(ctx context.Context, o Options, log io.Writer) error {
	project, err := filepath.Abs(o.Project)
	if err != nil {
		return err
	}
	directory := filepath.Dir(project)
	var store string
	if o.DryRun {
		// Read the atomically published lock and keep all fetches isolated.
		store, err = os.MkdirTemp("", "pomec-dependency-preview-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(store)
	} else {
		state, err := packageState(directory, true)
		if err != nil {
			return err
		}
		guard, err := acquire(ctx, filepath.Join(state, "guard"), true)
		if err != nil {
			return err
		}
		defer guard.Close()
		store = filepath.Join(state, "packages")
		if err = ensureDirectory(store, true); err != nil {
			return err
		}
	}
	current, err := readLock(directory)
	if err != nil {
		return err
	}
	next := current
	next.Packages = maps.Clone(current.Packages)
	requests, err := applyRequest(ctx, o, directory, next.Packages)
	if err != nil {
		return err
	}
	if len(requests) == 0 && reflect.DeepEqual(current.Packages, next.Packages) {
		_, err = fmt.Fprintln(log, "No source package changes")
		return err
	}
	resolver := newGraphResolver(ctx, store)
	previousSnapshots := snapshotTrees(current.Packages)
	kept := previousSnapshots
	defer func() {
		for digest := range resolver.created {
			if !kept[digest] {
				os.RemoveAll(filepath.Join(store, digest))
			}
		}
	}()
	for _, name := range slices.Sorted(maps.Keys(requests)) {
		request := requests[name]
		candidate := next.Packages[name]
		if o.Action == "upgrade" {
			candidate.Requirement = "*"
		}
		dep, err := resolver.resolve(directory, candidate, request.resolve, 1)
		if err != nil {
			return fmt.Errorf("source package %s: %w", name, err)
		}
		if o.Action == "upgrade" {
			dep.Requirement = upgradeRequirement(current.Packages[name], dep.Version)
		}
		if request.saveCaret {
			precedence, _, _ := strings.Cut(dep.Version, "+")
			dep.Requirement = "^" + precedence
		}
		if err = selectPackage(name, &dep, o.Compatibility, log); err != nil {
			return err
		}
		next.Packages[name] = dep
	}
	if o.DryRun {
		if err = validateLock(directory, next); err != nil {
			return err
		}
		before, after := map[string]dependency{}, map[string]dependency{}
		for name := range requests {
			before[name], after[name] = current.Packages[name], next.Packages[name]
		}
		if _, err = encodeLock(next); err != nil {
			return err
		}
		if err = previewChanges(log, "", before, after); err != nil {
			return err
		}
	}
	if o.RequireHosted {
		for _, name := range slices.Sorted(maps.Keys(requests)) {
			if err = checkPackage(name, next.Packages[name], hostedTarget, o.Compatibility); err != nil {
				return fmt.Errorf("hosted dependency check failed: %w", err)
			}
		}
	}
	if o.DryRun {
		return nil
	}
	if !reflect.DeepEqual(current.Packages, next.Packages) {
		if err = validateLock(directory, next); err != nil {
			return err
		}
		if err = writeLock(ctx, project, next); err != nil {
			return err
		}
		kept = snapshotTrees(next.Packages)
	}
	for digest := range previousSnapshots {
		if kept[digest] {
			continue
		}
		if err = os.RemoveAll(filepath.Join(store, digest)); err != nil {
			return fmt.Errorf("dependency changes saved; could not remove unused source snapshot: %w", err)
		}
	}
	if o.Action == "uninstall" {
		for _, name := range o.Arguments {
			if _, err = fmt.Fprintln(log, "Removed", name); err != nil {
				return err
			}
		}
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(next.Packages)) {
		if _, err = fmt.Fprintf(log, "%s %s\n", name, next.Packages[name].Version); err != nil {
			return err
		}
	}
	if len(next.Packages) == 0 {
		_, err = fmt.Fprintln(log, "No source packages installed")
	}
	return err
}

func applyRequest(ctx context.Context, o Options, directory string, packages map[string]dependency) (map[string]packageOperation, error) {
	requests := make(map[string]packageOperation)
	switch o.Action {
	case "install":
		return installRequests(ctx, o, directory, packages)
	case "update", "upgrade", "uninstall":
		names := o.Arguments
		if len(names) == 0 && o.Action != "uninstall" {
			names = slices.Sorted(maps.Keys(packages))
		}
		if len(names) == 0 && o.Action == "uninstall" {
			return nil, fmt.Errorf("uninstall requires at least one package name")
		}
		for _, name := range names {
			if _, exists := packages[name]; !exists {
				return nil, fmt.Errorf("source package is not installed: %s", name)
			}
			requests[name] = packageOperation{resolve: true}
		}
		if o.Action == "uninstall" {
			for name := range requests {
				delete(packages, name)
			}
			clear(requests)
		}
	default:
		return nil, fmt.Errorf("unknown source package operation %q", o.Action)
	}
	return requests, nil
}
