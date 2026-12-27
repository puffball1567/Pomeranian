package main

import (
	"context"
	"os"

	"github.com/puffball1567/pomeranian/internal/bootstrap"
	"github.com/puffball1567/pomeranian/internal/toolchain"
)

// Source installers use this file's presence to detect managed checker support.
func build(ctx context.Context, opts bootstrap.Options, cache string) error {
	if cache != "" {
		checker, err := toolchain.BootstrapChecker(ctx, cache, os.Stderr)
		if err != nil {
			return err
		}
		opts.Koichiro = checker
	}
	return bootstrap.Build(ctx, opts, os.Stderr)
}
