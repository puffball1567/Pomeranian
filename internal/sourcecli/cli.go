// Package sourcecli implements the shared Pomeranian source-generation command.
package sourcecli

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"os"
	"time"
)

// Run generates source artifacts using an existing checked frontend. The name
// selects the help label, not language semantics or the KIR format.
func Run(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	version := flags.Bool("version", false, "print compiler distribution version")
	var o sourcecompiler.Options
	boxSlots := flags.Int("box-slots", -1, "optional scalar-owner pool capacity, 0..4096; no total-heap bound")
	flags.StringVar(&o.Frontend, "frontend", "", "checked C++ frontend; defaults to the sibling pomeranian-frontend")
	FormatFlags(flags, &o, "cpp or kir")
	KIRLimitFlag(flags, &o)
	flags.BoolVar(&o.DebugLocations, "g", false, "emit original source locations")
	KoichiroChecksFlag(flags, &o)
	CPPDefinesFlag(flags, &o)
	flags.StringVar(&o.CPPBindings, "cpp-bindings", "", "explicit trusted C++ binding catalog JSON")
	flags.StringVar(&o.Koichiro, "koichiro", os.Getenv("KIR_KOICHIRO"), "Koichiro release executable (defaults to the installed selection or koichiro on PATH)")
	flags.Func("I", "native include directory for Koichiro (repeatable)", func(dir string) error {
		o.KoichiroIncludeDirs = append(o.KoichiroIncludeDirs, dir)
		return nil
	})
	flags.StringVar(&o.ModuleRoot, "module-root", "", "allowed source module root; defaults to the entry file directory")
	timeout := flags.Duration("timeout", 30*time.Second, "source generation and verification deadline")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *version {
		if flags.NArg() != 0 || flags.NFlag() != 1 {
			return fmt.Errorf("-version must be used alone")
		}
		_, err := fmt.Fprintln(stdout, name+" "+buildinfo.DisplayVersion())
		return err
	}
	if o.Frontend == "" {
		o.Frontend = DefaultFrontend()
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("accepts one source file or stdin")
	}
	boxSlotsSelected, koichiroSelected := false, false
	flags.Visit(func(f *flag.Flag) {
		boxSlotsSelected = boxSlotsSelected || f.Name == "box-slots"
		koichiroSelected = koichiroSelected || f.Name == "koichiro"
	})
	if boxSlotsSelected {
		if *boxSlots < 0 || *boxSlots > 4096 {
			return fmt.Errorf("-box-slots must be 0..4096")
		}
		n := uint32(*boxSlots)
		o.BoxSlots = &n
	}
	if *timeout <= 0 {
		return fmt.Errorf("-timeout must be positive")
	}
	if flags.NArg() == 1 && flags.Arg(0) != "-" {
		o.SourceFile = flags.Arg(0)
	}
	if err := o.Validate(); err != nil {
		return err
	}
	if !koichiroSelected && o.Koichiro == "" {
		if _, err := projectconfig.FillToolDefaults(&o.Koichiro, nil); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	o.KoichiroReviewLog = stderr
	data, err := sourcecompiler.GenerateChecked(ctx, o, stdin)
	if err != nil {
		return err
	}
	if o.Emit == "cpp" && !o.Header && !o.CABIHeader {
		// File-wide opt-ins configure subsequent analysis; these comments do
		// not certify the generated program or replace running the checker.
		if _, err = io.WriteString(stdout, koichirogate.ImplementationOptIns); err != nil {
			return err
		}
	}
	_, err = stdout.Write(data)
	return err
}
