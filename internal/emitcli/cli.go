// Package emitcli emits validated source artifacts without native compilation.
package emitcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourceartifact"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
)

func Run(parent context.Context, args []string, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("emit", args, diagnostics)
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
	source := o.Native.Source
	source.KoichiroReviewLog = diagnostics
	var data []byte
	if source.Emit == "asm" {
		o.Native.Source.Emit = "cpp"
		data, err = nativebuild.Assembly(ctx, o.Native, diagnostics)
	} else {
		data, err = sourcecompiler.GenerateChecked(ctx, source, nil)
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	cpp := source.Emit == "cpp" && !source.Header && !source.CABIHeader
	if o.Native.Output == "" || o.Native.Output == "-" {
		if cpp {
			if _, err = io.WriteString(output, koichirogate.ImplementationOptIns); err != nil {
				return err
			}
		}
		_, err = output.Write(data)
		return err
	}
	protected, err := inputs(o.Native)
	if err != nil {
		return err
	}
	parts := [][]byte{data}
	if cpp {
		parts = [][]byte{[]byte(koichirogate.ImplementationOptIns), data}
	}
	if err = sourceartifact.Write(ctx, o.Native.Output, parts, protected); err != nil {
		return err
	}
	_, err = fmt.Fprintln(diagnostics, "Emitted", o.Native.Output)
	return err
}
