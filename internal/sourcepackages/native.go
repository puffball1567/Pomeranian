package sourcepackages

import (
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
)

const hostedTarget = "linux-x86_64"

type settingsMap = map[string]nativecompat.Settings

// Address transitive dependencies by their import path in the package graph.
// Equal leaf names can have different settings in independent subtrees.
func selectPackage(name string, dep *dependency, settings settingsMap, log io.Writer) error {
	if dep.Compatibility != nil || settings[name] != (nativecompat.Settings{}) || dep.Native != nil {
		r, err := dep.Compatibility.Select(hostedTarget, settings[name])
		if err != nil {
			return fmt.Errorf("source package %s: %w", name, err)
		}
		dep.Native = &r
		if len(r.Missing) > 0 {
			fmt.Fprintln(log, r.Check(name))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(dep.Children)) {
		child := dep.Children[key]
		if err := selectPackage(name+"/"+key, &child, settings, log); err != nil {
			return err
		}
		dep.Children[key] = child
	}
	return nil
}

func checkPackage(name string, dep dependency, target string, settings settingsMap) error {
	r, err := dep.Compatibility.Select(target, settings[name])
	if err != nil {
		return fmt.Errorf("source package %s: %w", name, err)
	}
	if dep.Native != nil && !reflect.DeepEqual(*dep.Native, r) || dep.Native == nil && settings[name] != (nativecompat.Settings{}) {
		return fmt.Errorf("native compatibility changed for %s. Run pomec install", name)
	}
	if err := r.Check(name); err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(dep.Children)) {
		if err := checkPackage(name+"/"+key, dep.Children[key], target, settings); err != nil {
			return err
		}
	}
	return nil
}

// CheckNative is called while the frontend holds the verified source graph.
func CheckNative(project, target string) error {
	if project == "" || target == "" {
		return nil
	}
	root := filepath.Dir(project)
	lock, err := readLock(root)
	if err != nil {
		return err
	}
	c, err := projectconfig.Read(project)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(lock.Packages)) {
		if err := checkPackage(name, lock.Packages[name], target, c.Native.Compatibility); err != nil {
			return err
		}
	}
	if c.Package != nil && c.Package.VcpkgManifest != nil {
		dir := filepath.Dir(c.FilePath(*c.Package.VcpkgManifest))
		if dir != root {
			root = dir
			lock, err = readLock(dir)
			if err != nil {
				return err
			}
		}
	}
	return checkVcpkg(root, lock, target, c.Native.Compatibility)
}
