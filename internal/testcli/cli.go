// Package testcli runs explicit or discovered Pomeranian test programs.
package testcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/nativerun"
	"io"
)

func Run(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("test", args, diagnostics)
	if err != nil {
		return err
	}
	passed, skipped := 0, 0
	started := false
	for _, item := range o.Targets {
		if err := ctx.Err(); err != nil {
			return err
		}
		if item.Skip != "" {
			if _, err := fmt.Fprintf(diagnostics, "SKIP %s: %s\n", item.Name, item.Skip); err != nil {
				return err
			}
			skipped++
			continue
		}
		if !started {
			if err := o.Prebuild(ctx, diagnostics); err != nil {
				return err
			}
			started = true
		}
		err := runCase(ctx, o.ForSelection(item), output, diagnostics)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if _, e := fmt.Fprintf(diagnostics, "FAIL %s: %v\n", item.Name, err); e != nil {
				return e
			}
			continue
		}
		if _, err := fmt.Fprintln(diagnostics, "PASS", item.Name); err != nil {
			return err
		}
		passed++
	}
	if total := len(o.Targets) - skipped; passed != total {
		return fmt.Errorf("%d of %d test programs passed", passed, total)
	}
	_, err = fmt.Fprintf(diagnostics, "%d test programs passed\n", passed)
	return err
}

func runCase(ctx context.Context, o buildcli.Options, output, diagnostics io.Writer) error {
	prep, cancel := context.WithTimeout(ctx, o.BuildTimeout)
	defer cancel()
	cleanup, err := o.PrepareInputs(prep, diagnostics)
	if err != nil {
		return err
	}
	defer cleanup()
	return nativerun.Run(ctx, nativerun.Options{Build: o.Native, Env: o.Env, BuildTimeout: o.BuildTimeout, RunTimeout: o.RunTimeout}, nil, output, diagnostics)
}
