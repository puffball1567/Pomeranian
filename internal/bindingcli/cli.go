// Package bindingcli drives explicit declaration selection through Clang.
package bindingcli

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"io"
	"os"
)

type includes []string

func (i *includes) String() string     { return fmt.Sprint([]string(*i)) }
func (i *includes) Set(s string) error { *i = append(*i, s); return nil }

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	return RunNamed(ctx, "pomeranian-bindings", args, stdout, stderr)
}

// RunNamed lets compatibility entrypoints retain their own diagnostic label
// while sharing all declaration selection, validation and output behavior.
func RunNamed(ctx context.Context, name string, args []string, stdout, stderr io.Writer) error {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(stderr)
	version := f.Bool("version", false, "print compiler distribution version")
	plan := f.String("plan", "", "JSON declaration selections and reviewed contracts")
	o := cppbindings.DiscoveryOptions{}
	f.StringVar(&o.Clang, "clang", "", "Clang C++ executable (defaults to the installed selection or clang++)")
	f.StringVar(&o.Target, "target", "", "Clang target triple")
	f.StringVar(&o.Sysroot, "sysroot", "", "Clang target sysroot")
	var dirs includes
	f.Var(&dirs, "I", "native include directory (repeatable)")
	f.Func("D", "native preprocessor definition NAME or NAME=TOKEN (repeatable)", func(value string) error {
		o.Defines = append(o.Defines, value)
		return nil
	})
	if err := f.Parse(args); err != nil {
		return err
	}
	if *version {
		if f.NArg() != 0 || f.NFlag() != 1 {
			return fmt.Errorf("-version must be used alone")
		}
		_, err := fmt.Fprintln(stdout, name+" "+buildinfo.DisplayVersion())
		return err
	}
	if *plan == "" || f.NArg() != 0 {
		return fmt.Errorf("usage: %s -plan selections.json [-I include-directory] [-D NAME=TOKEN]", name)
	}
	clangSelected := false
	f.Visit(func(entry *flag.Flag) { clangSelected = clangSelected || entry.Name == "clang" })
	if !clangSelected {
		if _, err := projectconfig.FillToolDefaults(nil, &o.Clang); err != nil {
			return err
		}
	}
	input, err := os.Open(*plan)
	if err != nil {
		return err
	}
	p, err := cppbindings.DecodeDiscoveryPlan(input)
	closeErr := input.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	o.IncludeDirs = []string(dirs)
	b, err := cppbindings.Discover(ctx, p, o)
	if err != nil {
		return err
	}
	_, err = stdout.Write(b)
	return err
}
