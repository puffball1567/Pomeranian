// pomeranian-dist creates a verified local development source candidate.
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/distribution"
	"io"
	"os"
	"time"
)

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("pomeranian-dist", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o distribution.Options
	flags.StringVar(&o.Root, "root", ".", "repository root")
	flags.StringVar(&o.Bundle, "bundle", "build/pomeranian", "checked compiler bundle")
	flags.StringVar(&o.SmokeReport, "smoke-report", "", "completed schema-2 public-command smoke report")
	flags.StringVar(&o.Output, "out", "", "new local development-candidate directory")
	timeout := flags.Duration("timeout", 2*time.Minute, "source packaging deadline")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *timeout <= 0 {
		return fmt.Errorf("unexpected arguments or invalid deadline")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := distribution.Create(ctx, o)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Created Pomeranian %s development source candidate (%d files).\nRedistribution is not approved by this command.\n", result.Version, len(result.Files))
	return err
}
func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
