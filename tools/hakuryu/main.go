// hakuryu is the compatibility entry for the Pomeranian source-generation command.
package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"io"
	"os"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	return sourcecli.Run("hakuryu", args, stdin, stdout, stderr)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
