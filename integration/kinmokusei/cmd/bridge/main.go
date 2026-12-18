package main

import (
	"flag"
	"fmt"
	"os"

	bridge "github.com/puffball1567/kinmokusei/kirbridge"
	"github.com/puffball1567/pomeranian/kir"
)

func main() {
	backend := flag.String("backend", "kir", "kir, go or cpp")
	entry := flag.String("entry", "result", "zero-argument scalar entry function")
	executable := flag.Bool("executable", false, "emit a complete hosted Go/C++ program")
	library := flag.String("library", "", "emit an explicit public library in this Go package/C++ namespace")
	header := flag.Bool("header", false, "emit the C++ library public header instead of implementation")
	flag.Parse()
	var m kir.Module
	var err error
	if *library != "" && *executable || *header && (*library == "" || *backend != "cpp") {
		err = fmt.Errorf("-library cannot combine with -executable; -header requires -library and -backend cpp")
	} else if *library != "" {
		m, err = bridge.CheckAndLowerLibrary(flag.Args())
		m.Name = *library
	} else {
		m, err = bridge.CheckAndLower(flag.Args(), *entry)
	}
	var output []byte
	if err == nil && *library != "" && *backend != "kir" {
		var artifact kir.LibraryArtifact
		artifact, err = kir.EmitLibrary(m, kir.Backend(*backend), *library)
		output = artifact.Source
		if *header {
			output = artifact.Header
		}
	} else {
		if err == nil && *executable {
			output, err = kir.EmitExecutable(m, kir.Backend(*backend))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if _, err = os.Stdout.Write(output); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
		if err == nil {
			switch *backend {
			case "kir":
				output, _, err = kir.Encode(m)
			case "go":
				output, err = kir.EmitGo(m, "main")
			case "cpp":
				output, err = kir.EmitCPP(m)
			default:
				err = fmt.Errorf("unsupported backend %q", *backend)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
