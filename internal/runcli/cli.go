// Package runcli exposes checked build-and-execute through the canonical CLI.
package runcli

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/nativerun"
	"io"
)

func Run(parent context.Context, args []string, input io.Reader, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("run", args, diagnostics)
	if err != nil {
		return err
	}
	if err = o.Prebuild(parent, diagnostics); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	cleanup, err := o.PrepareInputs(ctx, diagnostics)
	if err != nil {
		return err
	}
	defer cleanup()
	return nativerun.Run(parent, nativerun.Options{Env: o.Env, Build: o.Native, BuildTimeout: o.BuildTimeout, RunTimeout: o.RunTimeout, Args: o.ProgramArgs}, input, output, diagnostics)
}
