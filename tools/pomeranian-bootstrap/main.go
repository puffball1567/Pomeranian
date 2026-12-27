// pomeranian-bootstrap builds a native-checked source distribution command bundle.
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bootstrap"
	"os"
	"time"
)

func main() {
	var o bootstrap.Options
	flag.StringVar(&o.Root, "root", ".", "repository root")
	flag.StringVar(&o.Output, "out", "", "new output directory; defaults to build/pomeranian")
	flag.StringVar(&o.Koichiro, "koichiro", os.Getenv("KIR_KOICHIRO"), "Koichiro release executable (defaults to koichiro on PATH)")
	flag.StringVar(&o.CXX, "cxx", "clang++", "C++20 compiler executable")
	flag.IntVar(&o.Jobs, "jobs", 1, "maximum parallel frontend compilations after Koichiro verification")
	checkerCache := flag.String("managed-checker-cache", "", "checker cache directory used by the compiler manager")
	timeout := flag.Duration("timeout", 25*time.Minute, "complete bootstrap deadline")
	flag.Parse()
	if flag.NArg() != 0 || *timeout <= 0 || o.Jobs < 1 {
		fmt.Fprintln(os.Stderr, "unexpected arguments or invalid deadline or job count")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if err := build(ctx, o, *checkerCache); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
