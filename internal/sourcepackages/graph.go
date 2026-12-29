package sourcepackages

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type releaseKey struct{ repository, commit string }

type graphResolver struct {
	releases releaseIndex
	ctx      context.Context
	store    string
	active   map[releaseKey]bool
	created  map[string]bool
	count    int
}

func newGraphResolver(ctx context.Context, store string) *graphResolver {
	return &graphResolver{
		ctx: ctx, store: store, releases: make(releaseIndex),
		active: map[releaseKey]bool{}, created: map[string]bool{},
	}
}

func (r *graphResolver) resolve(parent string, previous dependency, update bool, depth int) (dependency, error) {
	r.count++
	if depth > maxPackageDepth || r.count > maxPackageGraph {
		return dependency{}, fmt.Errorf("source package dependency graph exceeds its size or depth limit")
	}
	repository, err := childRepository(parent, previous.Repository)
	if err != nil {
		return dependency{}, err
	}
	dep, added, err := r.materialize(repository, previous, update)
	if err != nil {
		return dependency{}, err
	}
	if added {
		r.created[dep.Tree] = true
	}
	key := releaseKey{repository, dep.Commit}
	if r.active[key] {
		return dependency{}, fmt.Errorf("cyclic source package dependency at %s version %s", dep.Repository, dep.Version)
	}
	r.active[key] = true
	defer delete(r.active, key)
	requests, err := dependencyRequests(filepath.Join(r.store, dep.Tree), dep)
	if err != nil {
		return dependency{}, err
	}
	if !update {
		if err = checkLockedRequests(requests, previous.Children); err != nil {
			return dependency{}, err
		}
	}
	dep.Children = nil
	if len(requests) != 0 {
		dep.Children = make(map[string]dependency, len(requests))
	}
	for _, name := range slices.Sorted(maps.Keys(requests)) {
		request := requests[name]
		next := previous.Children[name]
		if !matchesRequest(next, request) {
			next = dependency{Repository: request.Repository, Requirement: request.Version, Entry: request.Entry}
		}
		child, err := r.resolve(repository, next, update, depth+1)
		if err != nil {
			return dependency{}, fmt.Errorf("dependency %s: %w", name, err)
		}
		dep.Children[name] = child
	}
	return dep, nil
}

func snapshotTrees(packages map[string]dependency) map[string]bool {
	trees := map[string]bool{}
	var collect func(map[string]dependency)
	collect = func(entries map[string]dependency) {
		for _, dep := range entries {
			trees[dep.Tree] = true
			collect(dep.Children)
		}
	}
	collect(packages)
	return trees
}

func (r *graphResolver) materialize(repository string, dep dependency, resolve bool) (dependency, bool, error) {
	var selected release
	if resolve {
		var err error
		selected, err = r.releases.selectRelease(r.ctx, repository, dep.Requirement)
		if err != nil {
			return dep, false, err
		}
		if pinned, ok := parseVersion(dep.Version); ok && pinned.compare(selected.version) >= 0 {
			selected = release{}
		}
	}
	if selected.tag == "" {
		snapshot := filepath.Join(r.store, dep.Tree)
		if _, err := os.Lstat(snapshot); err == nil {
			if verifySnapshot(snapshot, dep) == nil {
				return dep, false, nil
			}
		} else if !os.IsNotExist(err) {
			return dep, false, err
		}
	} else {
		// A newer version has its own commit and snapshot checksum.
		dep.Version, dep.Commit, dep.Tree, dep.Manifest = "", "", "", ""
		dep.Compatibility = nil
		dep.Native = nil
	}
	return fetchPackage(r.ctx, r.store, repository, dep, selected)
}
