// Package sourcepackagecli handles the source dependency commands.
package sourcepackagecli

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
	"io"
	"strings"
	"time"
)

func Run(parent context.Context, action string, args []string, output, diagnostics io.Writer) error {
	if action == "search" {
		return runSearch(parent, args, output, diagnostics, publicSearchClient())
	}
	flags := flag.NewFlagSet("pomec "+action, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	project := flags.String("project", "pomec.json", "Pomeranian project file")
	timeout := flags.Duration("timeout", 5*time.Minute, "package operation deadline (vcpkg defaults to 30m)")
	source := flags.String("source", "", "package source (pomeranian or vcpkg)")
	var native vcpkgOptions
	flags.StringVar(&native.manifest, "vcpkg-manifest", "", "path to vcpkg.json")
	flags.StringVar(&native.root, "vcpkg-root", "", "vcpkg installation root (defaults to VCPKG_ROOT or PATH)")
	flags.StringVar(&native.triplet, "triplet", "", "vcpkg target triplet")
	if action == "update" {
		flags.BoolVar(&native.dryRun, "dry-run", false, "preview vcpkg registry baseline changes")
	}
	var entry string
	flags.Usage = func() {
		switch action {
		case "install":
			fmt.Fprintln(diagnostics, "Usage: pomec install [options] [NAME[@VERSION] ...]")
			fmt.Fprintln(diagnostics, "       pomec install [options] NAME REPOSITORY VERSION")
			fmt.Fprintln(diagnostics, "       pomec install [options] vcpkg:PORT ...")
		case "update":
			fmt.Fprintln(diagnostics, "Usage: pomec update [options] [NAME ...]")
		case "uninstall":
			fmt.Fprintln(diagnostics, "Usage: pomec uninstall [options] NAME ...")
		}
		flags.PrintDefaults()
	}
	if action == "install" {
		flags.StringVar(&entry, "entry", "", "override the package source entry (defaults to the registry entry or index.pome)")
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *timeout <= 0 {
		return fmt.Errorf("package operation deadline must be positive")
	}
	var entrySpecified, projectSpecified, timeoutSpecified bool
	flags.Visit(func(f *flag.Flag) {
		entrySpecified = entrySpecified || f.Name == "entry"
		projectSpecified = projectSpecified || f.Name == "project"
		timeoutSpecified = timeoutSpecified || f.Name == "timeout"
	})
	if entrySpecified && entry == "" {
		return fmt.Errorf("-entry requires a nonempty source path")
	}
	if *source != "" && *source != "pomeranian" && *source != "vcpkg" {
		return fmt.Errorf("unknown package source %q", *source)
	}
	qualified := false
	for _, argument := range flags.Args() {
		qualified = qualified || strings.HasPrefix(argument, "vcpkg:")
	}
	if *source == "vcpkg" || (qualified && *source == "") {
		if entrySpecified {
			return fmt.Errorf("-entry applies to Pomeranian source packages")
		}
		native.project, native.projectSpecified = *project, projectSpecified
		if !timeoutSpecified {
			*timeout = 30 * time.Minute
		}
		ctx, cancel := context.WithTimeout(parent, *timeout)
		defer cancel()
		return manageVcpkg(ctx, action, flags.Args(), *source == "vcpkg", native, output, diagnostics)
	}
	if qualified || native.manifest != "" || native.root != "" || native.triplet != "" || native.dryRun {
		return fmt.Errorf("select the vcpkg source for vcpkg dependencies and options")
	}
	config, err := projectconfig.Read(*project)
	if err != nil {
		return fmt.Errorf("project: %w", err)
	}
	var registry string
	if config.SourceRegistry != nil {
		registry = *config.SourceRegistry
	}
	ctx, cancel := context.WithTimeout(parent, *timeout)
	defer cancel()
	return sourcepackages.Manage(ctx, sourcepackages.Options{
		Project: config.Path, Action: action, Entry: entry, Registry: registry, Arguments: flags.Args(),
	}, output)
}
