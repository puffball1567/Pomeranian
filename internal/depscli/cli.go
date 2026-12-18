// Package depscli reports the compiler's source dependencies as JSON.
package depscli

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
)

func Run(parent context.Context, args []string, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("deps", args, diagnostics)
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
	report, err := sourcecompiler.Dependencies(ctx, o.Native.Source)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
