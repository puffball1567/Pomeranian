package sourcepackages

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

type Location struct {
	Importer, Name, Scope, Root, Entry string
	Compatibility                      *nativecompat.Declaration
}

// Open holds a shared guard until the frontend has read its source graph.
func Open(ctx context.Context, project string) ([]Location, func(), error) {
	if project == "" {
		return nil, func() {}, nil
	}
	directory := filepath.Dir(project)
	lock, err := readLock(directory)
	if err != nil {
		return nil, nil, err
	}
	if len(lock.Packages) == 0 {
		return nil, func() {}, nil
	}
	state, err := packageState(directory, false)
	if err != nil {
		return nil, nil, fmt.Errorf("source package state unavailable; run pomec install: %w", err)
	}
	guard, err := acquire(ctx, filepath.Join(state, "guard"), false)
	if err != nil {
		return nil, nil, fmt.Errorf("source package state unavailable; run pomec install: %w", err)
	}
	locations, err := loadLocations(directory, state)
	if err != nil {
		guard.Close()
		return nil, nil, err
	}
	return locations, func() { guard.Close() }, nil
}

func loadLocations(directory, state string) ([]Location, error) {
	lock, err := readLock(directory)
	if err != nil {
		return nil, err
	}
	store := filepath.Join(state, "packages")
	if len(lock.Packages) != 0 {
		if err = ensureDirectory(store, false); err != nil {
			return nil, err
		}
	}
	locator := packageLocator{store: store, edges: map[packageEdge]Location{}}
	for _, name := range slices.Sorted(maps.Keys(lock.Packages)) {
		packageLocation, err := locator.locate(lock.Packages[name])
		if err != nil {
			return nil, fmt.Errorf("source package %s unavailable; run pomec install: %w", name, err)
		}
		locator.add("", name, packageLocation)
	}
	return locator.locations(), nil
}

type packageEdge struct{ importer, name string }

type packageLocator struct {
	store string
	edges map[packageEdge]Location
}

func (l *packageLocator) locate(dep dependency) (Location, error) {
	root := filepath.Join(l.store, dep.Tree)
	if err := verifySnapshot(root, dep); err != nil {
		return Location{}, err
	}
	requests, err := dependencyRequests(root, dep)
	if err != nil {
		return Location{}, err
	}
	if err = checkLockedRequests(requests, dep.Children); err != nil {
		return Location{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Location{}, err
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "%s\x00", dep.Tree)
	children := map[string]Location{}
	for _, name := range slices.Sorted(maps.Keys(dep.Children)) {
		child, err := l.locate(dep.Children[name])
		if err != nil {
			return Location{}, fmt.Errorf("dependency %s: %w", name, err)
		}
		children[name] = child
		fmt.Fprintf(hash, "%s\x00%s\x00%s\x00", name, child.Scope, dep.Children[name].Entry)
	}
	scope := hex.EncodeToString(hash.Sum(nil))
	for name, child := range children {
		l.add(scope, name, child)
	}
	return Location{Scope: scope, Root: root, Entry: filepath.Join(root, filepath.FromSlash(dep.Entry)), Compatibility: dep.Compatibility}, nil
}

func (l *packageLocator) add(importer, name string, location Location) {
	location.Importer, location.Name = importer, name
	l.edges[packageEdge{importer, name}] = location
}

func (l *packageLocator) locations() []Location {
	locations := slices.Collect(maps.Values(l.edges))
	slices.SortFunc(locations, func(a, b Location) int {
		if a.Importer != b.Importer {
			return strings.Compare(a.Importer, b.Importer)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return locations
}

func packageState(directory string, create bool) (string, error) {
	state := filepath.Join(directory, ".pomec")
	return state, ensureDirectory(state, create)
}

func ensureDirectory(path string, create bool) error {
	if create {
		if err := os.Mkdir(path, 0755); err != nil && !os.IsExist(err) {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("source package directory %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("source package state must be a real directory: %s", path)
	}
	return nil
}
