// Package checkcli exposes the checked hosted syntax/type verification path.
package checkcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"io"
)

func Run(parent context.Context, args []string, diagnostics io.Writer) error {
	o, err := buildcli.Parse("check", args, diagnostics)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	cleanup, err := o.PrepareInputs(ctx, diagnostics)
	if err != nil {
		return err
	}
	defer cleanup()
	if err = nativebuild.Check(ctx, o.Native, diagnostics); err != nil {
		return err
	}
	_, err = fmt.Fprintln(diagnostics, "Checked", o.Native.Source.SourceFile)
	return err
}
