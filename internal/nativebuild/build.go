package nativebuild

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/freestandingaudit"
	"github.com/puffball1567/pomeranian/internal/projectcache"
	"io"
	"os"
	"path/filepath"
)

// Build generates and verifies C++ before invoking the native compiler. It
// stages beside the output for atomic replacement and never runs the program.
func Build(ctx context.Context, o Options, log io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := o.prepare(true, false); err != nil {
		return err
	}
	if err := o.checkOutput(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(o.Output), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(o.Output), ".pomec-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if o.Object && len(o.CPPSources) != 0 {
		return fmt.Errorf("bridge sources require a linked executable")
	}
	if o.Cache && !o.Object {
		store, err := projectcache.Open(o.Source.PackageProject)
		if err != nil {
			fmt.Fprintln(log, "Cache unavailable:", err)
		} else {
			o.store = &buildStore{Store: store}
			defer o.store.close()
			if len(o.CPPLibraries) > 0 {
				o.store.projectDigest, err = bundle.Digest(o.Source.PackageProject)
				if err != nil {
					return err
				}
			}
		}
	}
	checked, err := checkSource(ctx, o, stage, log)
	if err != nil {
		return err
	}
	binary := filepath.Join(stage, "program")
	var args []string
	if o.Object {
		args = append(args, "-c")
	} else {
		for _, dir := range o.LibraryDirs {
			args = append(args, "-L"+dir)
		}
		if o.RPath {
			for _, dir := range o.RuntimeLibraryDirs {
				args = append(args, "-Xlinker", "-rpath", "-Xlinker", dir)
			}
		}
		for _, name := range o.Libraries {
			args = append(args, "-l"+name)
		}
	}
	if checked.mmio != nil {
		err = compileMMIO(ctx, o.CXX, stage, checked, binary, log)
	} else if o.store != nil || len(o.CPPSources) > 0 {
		bridges, e := o.checkBridges(ctx, stage, checked.flags, log)
		if e != nil {
			return e
		}
		err = linkObjects(ctx, o, append([]checkedUnit{checked}, bridges...), stage, binary, args, log)
	} else {
		err = compile(ctx, o.CXX, stage, checked, binary, args, log)
	}
	if err != nil {
		return err
	}
	if err = validateArtifact(binary, o.Object); err != nil {
		return err
	}
	if checked.freestandingAudit != "" {
		if _, err := freestandingaudit.Inspect(binary, "EM_X86_64", ""); err != nil {
			return fmt.Errorf("freestanding %s object audit: %w", checked.freestandingAudit, err)
		}
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if o.store != nil && o.store.projectDigest != "" {
		if err = unchanged(o.Source.PackageProject, o.store.projectDigest); err != nil {
			return err
		}
	}
	if err = o.checkOutput(); err != nil {
		return err
	}
	return os.Rename(binary, o.Output)
}
