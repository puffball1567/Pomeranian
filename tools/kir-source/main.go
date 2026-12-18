// kir-source is the compatibility entry for Pomeranian source generation.
package main

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"io"
	"os"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	return sourcecli.Run("kir-source", args, stdin, stdout, stderr)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
