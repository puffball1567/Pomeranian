// Package fmtcli exposes the whitespace formatter for Pomeranian source files.
package fmtcli

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/internal/sourcefmt"
	"io"
)

func Run(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	f := flag.NewFlagSet("pomec fmt", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	check := f.Bool("check", false, "fail if any file needs formatting")
	write := f.Bool("w", false, "replace files with their formatted source")
	f.Usage = func() {
		fmt.Fprintln(diagnostics, "Usage: pomec fmt [-check|-w] source.pome [...]")
		f.PrintDefaults()
	}
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() == 0 || (*check && *write) || (!*check && !*write && f.NArg() != 1) {
		return fmt.Errorf("fmt takes one source for stdout or one or more sources with -check or -w")
	}
	changed := 0
	for _, path := range f.Args() {
		if err := ctx.Err(); err != nil {
			return err
		}
		input, info, err := readSource(path)
		if err != nil {
			return err
		}
		formatted, err := sourcefmt.Format(input, sourcecompiler.SourceLimit)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if !*check && !*write {
			_, err := io.WriteString(output, formatted)
			return err
		}
		if input == formatted {
			continue
		}
		changed++
		if *check {
			if _, err := fmt.Fprintln(diagnostics, "Needs formatting:", path); err != nil {
				return err
			}
		} else if err := replace(ctx, path, input, formatted, info); err != nil {
			return err
		}
	}
	if *check && changed != 0 {
		return fmt.Errorf("%d source files need formatting", changed)
	}
	return nil
}
