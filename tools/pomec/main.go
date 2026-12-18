// pomec compiles Pomeranian source through the checked frontend and KIR emitter.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/nativerun"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	return runContext(context.Background(), args, stdin, stdout, stderr)
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := runContext(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		code, diagnostic := exitStatus(err)
		if diagnostic {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(code)
	}
}

func exitStatus(err error) (int, bool) {
	var program *nativerun.ProgramExit
	if errors.As(err, &program) && program.Code > 0 && program.Code < 256 {
		return program.Code, false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return 124, true
	}
	if errors.Is(err, context.Canceled) {
		return 130, true
	}
	return 1, true
}
