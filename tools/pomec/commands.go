package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/checkcli"
	"github.com/puffball1567/pomeranian/internal/depscli"
	"github.com/puffball1567/pomeranian/internal/doctorcli"
	"github.com/puffball1567/pomeranian/internal/emitcli"
	"github.com/puffball1567/pomeranian/internal/fmtcli"
	"github.com/puffball1567/pomeranian/internal/initcli"
	"github.com/puffball1567/pomeranian/internal/lsp"
	"github.com/puffball1567/pomeranian/internal/runcli"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcepackagecli"
	"github.com/puffball1567/pomeranian/internal/testcli"
	"github.com/puffball1567/pomeranian/internal/toolchain"
	"io"
)

func runContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return sourcecli.Run(buildinfo.CompilerCommand, args, stdin, stdout, stderr)
	}
	switch args[0] {
	case "self", "use", "versions":
		return toolchain.Run(ctx, args, stdin, stdout, stderr)
	case "clean":
		return buildcli.Clean(args[1:], stderr)
	case "build":
		return buildcli.Run(ctx, args[1:], stderr)
	case "run":
		return runcli.Run(ctx, args[1:], stdin, stdout, stderr)
	case "check":
		return checkcli.Run(ctx, args[1:], stderr)
	case "emit":
		return emitcli.Run(ctx, args[1:], stdout, stderr)
	case "package":
		return buildcli.Package(ctx, args[1:], stderr)
	case "install", "outdated", "update", "upgrade", "uninstall", "search":
		return sourcepackagecli.Run(ctx, args[0], args[1:], stdout, stderr)
	case "doctor":
		return doctorcli.Run(ctx, args[1:], stdout, stderr)
	case "init":
		return initcli.Run(ctx, args[1:], stdout, stderr)
	case "test":
		return testcli.Run(ctx, args[1:], stdout, stderr)
	case "fmt":
		return fmtcli.Run(ctx, args[1:], stdout, stderr)
	case "lsp":
		return lsp.Run(ctx, args[1:], stdin, stdout, stderr)
	case "bindings":
		return bindingcli.RunNamed(ctx, "pomec bindings", args[1:], stdout, stderr)
	case "deps":
		return depscli.Run(ctx, args[1:], stdout, stderr)
	case "version":
		if len(args) != 1 {
			return fmt.Errorf("version accepts no arguments")
		}
		_, err := fmt.Fprintln(stdout, buildinfo.CompilerCommand+" "+buildinfo.DisplayVersion())
		return err
	case "help":
		if len(args) == 1 {
			return help(stdout)
		}
		if len(args) != 2 {
			return fmt.Errorf("usage: pomec help [command]")
		}
		if args[1] == "version" {
			_, err := fmt.Fprintln(stdout, "Usage: pomec version")
			return err
		}
		switch args[1] {
		case "self", "use", "versions", "clean", "build", "run", "check", "emit", "package", "install", "outdated", "update", "upgrade", "uninstall", "search", "doctor", "init", "test", "fmt", "lsp", "bindings", "deps":
			return runContext(ctx, []string{args[1], "-h"}, stdin, stdout, stdout)
		default:
			return fmt.Errorf("unknown help command %q", args[1])
		}
	case "-h", "--help":
		if len(args) == 1 {
			if err := help(stderr); err != nil {
				return err
			}
			return flag.ErrHelp
		}
	}
	return sourcecli.Run(buildinfo.CompilerCommand, args, stdin, stdout, stderr)
}

func help(output io.Writer) error {
	_, err := fmt.Fprint(output, `Usage of pomec:
  pomec build [options] source.pome       Build a checked executable or object
  pomec run [options] source.pome [-- …]  Build, execute and remove temporary files
  pomec check [options] source.pome       Check types, Koichiro and native syntax
  pomec emit [options] source.pome        Emit C++, KIR or host assembly
  pomec package [--c-shared] -library name -o dir source.pome
                                           Build and install a checked CMake package
  pomec search [query …]                  Search package catalogs and public repositories
  pomec install [name[@version] …]       Install or restore source packages
  pomec install vcpkg:port […]           Add and install vcpkg manifest dependencies
  pomec install name repository version  Install a source package directly from Git
  pomec outdated [--all] [--json]         Compare locked, allowed and latest stable versions
  pomec update [name …]                   Update within saved version constraints
  pomec upgrade [name …]                  Allow newer stable releases beyond direct constraints
  pomec uninstall name […]                Remove source packages
  pomec doctor [options]                   Inspect the selected toolchain
  pomec init [directory]                   Create a minimal project
  pomec test [options] [test.pome …]     Discover or run selected test programs
  pomec clean [--cache]                   Clear tracked project outputs and cached objects
  pomec fmt [-check|-w] source.pome      Format source whitespace
  pomec lsp [--stdio]                       Start the editor language server
  pomec bindings -plan selections.json     Generate a selected C++ binding catalog
  pomec deps [options] source.pome        Report source and catalog dependencies
  pomec self install [--version vX.Y.Z]   Install a compiler bundle
  pomec self update [--check] [--version vX.Y.Z]
                                       Update the compiler or check for updates
  pomec self uninstall [--dry-run]         Remove the managed compiler installation
  pomec versions [--remote]                List local or published versions
  pomec use [--offline] vX.Y.Z             Switch compiler versions
  pomec version                            Print the compiler version
  pomec help [command]                     Show help without running tools

build, run, check, emit, package, test, deps and doctor accept -project <pomec.json>.
With no source, project commands look for ./pomec.json.\nUse pomec help <command> for flags. Legacy source-generation flags remain
available directly, for example pomec -emit kir source.pome.
`)
	return err
}
