// Package buildcli implements the checked hosted native build command.
package buildcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/projectcache"
	"io"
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
		for _, t := range o.Targets {
			if err := buildTarget(parent, o.ForSelection(t), diagnostics); err != nil {
				return fmt.Errorf("example %s: %w", t.Name, err)
			}
		}
		return nil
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
