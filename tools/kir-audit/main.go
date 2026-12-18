// kir-audit checks a compiled freestanding ELF object for target dependencies.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/freestandingaudit"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("kir-audit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	machine := flags.String("machine", "", "required ELF machine, for example EM_X86_64")
	entry := flags.String("entry", "", "required exported C ABI function symbol")
	stackUsage := flags.String("stack-usage", "", "compiler -fstack-usage sidecar for this object")
	maxStackFrame := flags.Uint64("max-stack-frame-bytes", 0, "maximum static frame bytes per compiled function")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || *machine == "" || *entry == "" {
		return fmt.Errorf("expected -machine, -entry and one relocatable ELF object")
	}
	if (*stackUsage == "") != (*maxStackFrame == 0) {
		return fmt.Errorf("-stack-usage and a positive -max-stack-frame-bytes must be supplied together")
	}
	report, err := freestandingaudit.Inspect(flags.Arg(0), *machine, *entry)
	if err != nil {
		return err
	}
	if *stackUsage != "" {
		usage, err := freestandingaudit.InspectStackUsage(*stackUsage, *maxStackFrame)
		if err != nil {
			return err
		}
		report.StackUsage = &usage
	}
	return json.NewEncoder(stdout).Encode(report)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
