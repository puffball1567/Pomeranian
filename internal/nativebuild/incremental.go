package nativebuild

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/projectcache"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Locks are acquired during the serial verification phase. Each worker
// releases its own lock on completion. Build also releases all outstanding
// locks if verification fails or a job is cancelled before it starts.
type buildStore struct {
	projectcache.Store
	unlocks       []func()
	projectDigest string
}

func (s *buildStore) close() {
	for _, unlock := range s.unlocks {
		unlock()
	}
}

type objectSlot struct {
	store          projectcache.Store
	id, key        string
	hit            bool
	unlock         func()
	implementation sourcecompiler.Implementation
}

// Private library settings are represented by the flags of the affected
// units. Keep all other project fields in the key and still reject edits
// to the project file during a build.
func (s *buildStore) projectKey(path string) (string, error) {
	current, err := bundle.Digest(path)
	if err != nil || s.projectDigest != current {
		return "", fmt.Errorf("project settings changed during build")
	}
	c, err := projectconfig.Read(path)
	if err != nil {
		return "", err
	}
	c.Native.CPP.Libraries = nil
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func fingerprint(ctx context.Context, o Options, u checkedUnit, impl sourcecompiler.Implementation, id string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	inputs := []string{self, o.Koichiro, o.CXX, o.Source.Frontend, o.Source.PackageProject}
	companion, err := koichirogate.Companion(o.Koichiro)
	if err != nil {
		return "", err
	}
	if companion != "" {
		inputs = append(inputs, companion)
	}
	if id == o.Source.SourceFile {
		deps, err := sourcecompiler.Dependencies(ctx, o.Source)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, deps.Sources...)
	} else {
		inputs = append(inputs, id)
	}
	hashes := map[string]string{}
	for _, file := range inputs {
		var digest string
		if file == o.Source.PackageProject && o.store.projectDigest != "" {
			digest, err = o.store.projectKey(file)
		} else {
			digest, err = bundle.Digest(file)
		}
		if err != nil {
			return "", err
		}
		hashes[file] = digest
	}
	catalog := ""
	if o.Source.CPPBindings != "" {
		catalog, err = bundle.Digest(o.Source.CPPBindings)
		if err != nil {
			return "", err
		}
	}
	env := os.Environ()
	sort.Strings(env)
	h := sha256.New()
	// Include all gate inputs, even contracts with no effect on emitted text.
	impl.CPP = nil
	if err = json.NewEncoder(h).Encode([]any{"checked-object-v1", runtime.GOOS, runtime.GOARCH,
		hashes, env, catalog, id, u.digest, u.flags, o.Source.KoichiroChecks, impl}); err != nil {
		return "", err
	}

	// Preprocess only. Keep include locations, comments (Koichiro annotations)
	// and macro expansion. A relative unit name avoids random staging paths.
	args := append([]string{}, u.flags...)
	depsFile := u.path + ".d"
	defer os.Remove(depsFile)
	args = append(args, "-E", "-CC", "-MD", "-MT", "unit", "-MF", depsFile, filepath.Base(u.path))
	cmd := exec.CommandContext(ctx, o.CXX, args...)
	cmd.Dir = filepath.Dir(u.path)
	cmd.Stdout = h
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("preprocessor: %w", err)
	}
	headers, err := dependencyHashes(depsFile, filepath.Base(u.path))
	if err != nil {
		return "", err
	}
	if err = json.NewEncoder(h).Encode(headers); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// A damaged or non-relocatable entry is a miss, including on the fast path.
func (s *objectSlot) restore(path string) error {
	data, ok := s.store.Load(s.id, s.key)
	if !ok {
		return nil
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if validateArtifact(path, true) != nil {
		return os.Remove(path)
	}
	s.hit = true
	return nil
}

func (o Options) verifyUnit(ctx context.Context, u *checkedUnit, impl sourcecompiler.Implementation, id string, log io.Writer) error {
	work := filepath.Dir(u.path)
	if o.store != nil {
		key, err := fingerprint(ctx, o, *u, impl, id)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			fmt.Fprintf(log, "Cache unavailable for %s: %v\n", id, err)
		} else {
			u.slot = objectSlot{store: o.store.Store, id: id, key: key, implementation: impl}
			if err := u.slot.restore(u.path + ".o"); err != nil {
				return err
			}
			if !u.slot.hit {
				unlock, err := o.store.Lock(ctx, id, key)
				if err != nil {
					return fmt.Errorf("lock checked object %s: %w", id, err)
				}
				o.store.unlocks = append(o.store.unlocks, unlock)
				u.slot.unlock = unlock
				if err := u.slot.restore(u.path + ".o"); err != nil {
					return err
				}
				if u.slot.hit {
					unlock()
				}
			}
			if u.slot.hit {
				fmt.Fprintf(log, "Reused Koichiro verification and object: %s\n", id)
				return unchanged(u.path, u.digest)
			}
		}
	}
	if err := verifyImplementation(ctx, impl, o.Koichiro, u.path, work, "", u.flags, log); err != nil {
		return err
	}
	return unchanged(u.path, u.digest)
}

func (o Options) buildObject(ctx context.Context, u checkedUnit, log io.Writer) (string, error) {
	if u.slot.unlock != nil {
		defer u.slot.unlock()
	}
	output := u.path + ".o"
	if !u.slot.hit {
		if err := compile(ctx, o.CXX, filepath.Dir(u.path), u, output, []string{"-c"}, log); err != nil {
			return "", err
		}
		if err := validateArtifact(output, true); err != nil {
			return "", err
		}
	}
	if s := u.slot; s.key != "" {
		key, err := fingerprint(ctx, o, u, s.implementation, s.id)
		if err != nil || key != s.key {
			return "", fmt.Errorf("checked build inputs changed during build: %s", s.id)
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if !s.hit {
			if err := s.store.Save(s.id, key, output); err != nil {
				fmt.Fprintln(log, "Cannot save project object:", err)
			}
		}
	}
	return output, nil
}

func linkObjects(ctx context.Context, o Options, units []checkedUnit, stage, output string, args []string, log io.Writer) error {
	var flags []string
	for _, flag := range units[0].flags {
		if flag == "-pthread" || strings.HasPrefix(flag, "-O") {
			flags = append(flags, flag)
		}
	}
	objects, err := buildObjects(ctx, o, units, log)
	if err != nil {
		return err
	}
	flags = append(flags, objects...)
	flags = append(flags, "-o", output)
	cmd := exec.CommandContext(ctx, o.CXX, append(flags, args...)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = stage, log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("native link: %w", err)
	}
	return nil
}
