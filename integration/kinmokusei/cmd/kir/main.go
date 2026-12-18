// Command kir is a provisional compiler entry point for the new source
// language. KIR remains its intermediate representation. The checked frontend
// is currently reused from Kinmokusei; the product output is C++ only.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	bridge "github.com/puffball1567/kinmokusei/kirbridge"
	"github.com/puffball1567/pomeranian/kir"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("kir", flag.ContinueOnError)
	flags.SetOutput(stderr)
	emit := flags.String("emit", "cpp", "cpp, ir, or header (public C++ library header)")
	entry := flags.String("entry", "result", "zero-argument scalar entry function")
	executable := flags.Bool("executable", false, "include a hosted entry point that prints the scalar result")
	library := flags.String("library", "", "emit a public C++ library in this namespace")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *emit != "cpp" && *emit != "ir" && *emit != "header" {
		return fmt.Errorf("unsupported emission %q: expected cpp, ir, or header; Go output is not a language target", *emit)
	}
	if *executable && (*emit != "cpp" || *library != "") {
		return fmt.Errorf("-executable requires -emit cpp without -library")
	}
	if *emit == "header" && *library == "" {
		return fmt.Errorf("-emit header requires -library")
	}
	if len(flags.Args()) == 0 {
		return fmt.Errorf("at least one source file is required")
	}
	var m kir.Module
	var err error
	if *library != "" {
		m, err = bridge.CheckAndLowerLibrary(flags.Args())
		m.Name = *library
	} else {
		m, err = bridge.CheckAndLower(flags.Args(), *entry)
	}
	if err != nil {
		return err
	}
	var output []byte
	switch {
	case *emit == "ir":
		output, _, err = kir.Encode(m)
	case *library != "":
		var artifact kir.LibraryArtifact
		artifact, err = kir.EmitLibrary(m, kir.BackendCPP, *library)
		output = artifact.Source
		if *emit == "header" {
			output = artifact.Header
		}
	case *executable:
		output, err = kir.EmitExecutable(m, kir.BackendCPP)
	default:
		output, err = kir.EmitCPP(m)
	}
	if err != nil {
		return err
	}
	_, err = stdout.Write(output)
	return err
}
