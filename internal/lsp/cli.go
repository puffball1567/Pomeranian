package lsp

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os/exec"

	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func Run(ctx context.Context, args []string, input io.Reader, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("pomec lsp", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	stdio := flags.Bool("stdio", true, "use standard streams")
	frontend := flags.String("frontend", sourcecli.DefaultFrontend(), "checked frontend; defaults to the sibling pomeranian-frontend")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if !*stdio || flags.NArg() != 0 {
		return fmt.Errorf("usage: pomec lsp [--stdio] [-frontend path]")
	}
	if *frontend == "" {
		return fmt.Errorf("pomec lsp requires the bundled frontend or -frontend")
	}
	path, err := exec.LookPath(*frontend)
	if err != nil {
		return fmt.Errorf("pomec lsp frontend: %w", err)
	}
	if stream, ok := input.(io.ReadCloser); ok {
		stop := context.AfterFunc(ctx, func() { _ = stream.Close() })
		defer stop()
	}
	return Serve(ctx, input, output, func(ctx context.Context, text string) error {
		return sourcecompiler.CheckBuffer(ctx, path, text)
	})
}
