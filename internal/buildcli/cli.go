// Package buildcli implements the checked hosted native build command.
package buildcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/projectcache"
	"io"
	"slices"
)

func Run(parent context.Context, args []string, diagnostics io.Writer) error {
	o, err := Parse("build", args, diagnostics)
	if err != nil {
		return err
	}
	if err = o.Prebuild(parent, diagnostics); err != nil {
		return err
	}
	if o.all {
		return nativebuild.RunJobs(parent, o.Native.Jobs, len(o.Targets), diagnostics, func(ctx context.Context, i, budget int, log io.Writer) error {
			target := o.Targets[i]
			selected := o.ForSelection(target)
			selected.Native.Jobs = budget
			selected.Native.ProtectedInputs = slices.Clip(selected.Native.ProtectedInputs)
			if err := buildTarget(ctx, selected, log); err != nil {
				return fmt.Errorf("example %s: %w", target.Name, err)
			}
			return nil
		})
	}
	return buildTarget(parent, o, diagnostics)
}
func buildTarget(parent context.Context, o Options, diagnostics io.Writer) error {
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	cleanup, err := o.PrepareInputs(ctx, diagnostics)
	if err != nil {
		return err
	}
	defer cleanup()
	if err = nativebuild.Build(ctx, o.Native, diagnostics); err != nil {
		return err
	}
	if o.Project.Path != "" && !o.Native.Object {
		store, e := projectcache.Open(o.Project.Path)
		if e == nil {
			e = store.Record(o.Project.Path, o.Native.Output)
		}
		if e != nil {
			fmt.Fprintln(diagnostics, "Output tracking unavailable:", e)
		}
	}
	_, err = fmt.Fprintln(diagnostics, "Built", o.Native.Output)
	return err
}
