// hakuryu-bindings is the compatibility entry for Pomeranian binding generation.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"os"
)

func main() {
	if err := bindingcli.RunNamed(context.Background(), "hakuryu-bindings", os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
