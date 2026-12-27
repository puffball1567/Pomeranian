package sourcepackages

import (
	"context"
	"fmt"
	"strings"
)

type release struct {
	tag, object string
	version     version
}

// An invocation observes one set of tags per repository, even if multiple
// edges in the dependency graph request different versions of the same code.
type releaseIndex map[string][]release

func (index releaseIndex) list(ctx context.Context, repository string) ([]release, error) {
	if known, ok := index[repository]; ok {
		return known, nil
	}
	tags, err := gitOutput(ctx, "ls-remote", "--tags", "--refs", "--", repository)
	if err != nil {
		return nil, err
	}
	var releases []release
	for _, line := range strings.Split(tags, "\n") {
		object, ref, ok := strings.Cut(line, "\t")
		tag, tagged := strings.CutPrefix(ref, "refs/tags/")
		selected, valid := parseVersion(tag)
		if ok && tagged && valid && commitID.MatchString(object) {
			releases = append(releases, release{tag: tag, object: object, version: selected})
		}
	}
	index[repository] = releases
	return releases, nil
}

func bestMatch(releases []release, requested constraint) release {
	var best release
	for _, candidate := range releases {
		if requested.allows(candidate.version) && candidate.preferredTo(best) {
			best = candidate
		}
	}
	return best
}

func (index releaseIndex) selectRelease(ctx context.Context, repository, requirement string) (release, error) {
	requested, err := parseConstraint(requirement)
	if err != nil {
		return release{}, err
	}
	releases, err := index.list(ctx, repository)
	if err != nil {
		return release{}, err
	}
	best := bestMatch(releases, requested)
	if best.tag == "" {
		return best, fmt.Errorf("no Git release matches %q", requirement)
	}
	return best, nil
}

func (r release) preferredTo(other release) bool {
	if other.tag == "" {
		return true
	}
	if order := r.version.compare(other.version); order != 0 {
		return order > 0
	}
	// Preserve the plain tag when several builds have equal precedence.
	if (r.version.build == "") != (other.version.build == "") {
		return r.version.build == ""
	}
	return r.tag > other.tag
}
