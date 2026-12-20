package toolchain

import (
	"context"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"runtime"
	"strings"
	"time"
)

const usage = `Usage:
  pomec self install [--version vX.Y.Z | --from BUNDLE | --source DIR --version vX.Y.Z]
  pomec self update [--check] [--version vX.Y.Z]
  pomec self uninstall [--version vX.Y.Z] [--dry-run] [--yes]
  pomec use [--offline] vX.Y.Z
  pomec versions [list] [--remote]

Install and select a compiler in ~/.local/bin (or absolute POMEC_BIN).
Use pomec versions --remote to find a release and pomec use X.Y.Z to select it
by number, including releases marked as prereleases. Use also accepts vX.Y.Z.
Automatic updates select stable releases. A versioned Go launcher defaults to
its own release on self install. Source builds accept --jobs N. Only use trusted
local bundles and checkouts. Project packages use pomec install and pomec update.
`

type options struct {
	from, source, requested         string
	jobs                            int
	offline, remote, check, preview bool
}

func Run(ctx context.Context, args []string, in io.Reader, out, log io.Writer) error {
	m, err := newManager(log)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	m.in = in
	return m.run(ctx, args, out)
}

func (m manager) run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("missing compiler action")
	}
	action := args[0]
	args = args[1:]
	if action == "self" {
		if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
			fmt.Fprint(m.log, usage)
			return flag.ErrHelp
		}
		action, args = args[0], args[1:]
		if action == "uninstall" {
			return m.uninstall(ctx, args, out)
		}
		if action != "install" && action != "update" {
			return fmt.Errorf("expected pomec self install, update or uninstall")
		}
	}
	var o options
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	f.SetOutput(m.log)
	f.Usage = func() { fmt.Fprint(m.log, usage) }
	switch action {
	case "install":
		f.StringVar(&o.from, "from", "", "trusted local bundle")
		f.StringVar(&o.source, "source", "", "trusted local checkout")
	case "update":
		f.BoolVar(&o.check, "check", false, "check only")
	case "use":
		f.BoolVar(&o.offline, "offline", false, "installed versions only")
	case "versions":
		if len(args) > 0 && args[0] == "list" {
			args = args[1:]
		}
		f.BoolVar(&o.remote, "remote", false, "official releases")
	default:
		return fmt.Errorf("unknown compiler action")
	}
	if action == "install" || action == "update" {
		f.StringVar(&o.requested, "version", "", "exact version")
		f.BoolVar(&o.preview, "prerelease", false, "include prereleases")
	}
	if action != "versions" {
		f.IntVar(&o.jobs, "jobs", min(runtime.NumCPU(), 4), "parallel compiler jobs")
	}
	if err := f.Parse(args); err != nil {
		return err
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("compiler installation currently supports Linux x86-64")
	}
	if action != "versions" && (o.jobs < 1 || o.jobs > 256) {
		return fmt.Errorf("--jobs must be between 1 and 256")
	}
	if action == "use" {
		if f.NArg() != 1 {
			return fmt.Errorf("usage: pomec use [--offline] vX.Y.Z")
		}
		o.requested = f.Arg(0)
		if o.requested == "" {
			return fmt.Errorf("version is required")
		}
	} else if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(f.Args(), " "))
	}
	current, err := m.active()
	if err != nil {
		return err
	}
	if action == "versions" {
		return m.list(ctx, current, o.remote, out)
	}
	if o.from != "" {
		if o.requested != "" || o.source != "" || o.preview {
			return fmt.Errorf("--from selects the version from a local bundle")
		}
		b, _, err := bundle.Read(o.from)
		if err != nil {
			return err
		}
		o.requested = b.Version
	}
	if o.source != "" && o.requested == "" {
		return fmt.Errorf("--source requires --version")
	}
	if action == "update" && current == "" {
		return fmt.Errorf("no active compiler, run pomec self install first")
	}
	if action == "install" && o.requested == "" && !o.preview {
		if v, err := version(m.moduleVersion); err == nil && m.moduleVersion == "v"+v {
			o.requested = m.moduleVersion
		}
	}
	exact := o.requested != ""
	if !exact {
		entries, err := m.releases(ctx, o.preview)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return fmt.Errorf("no eligible release for automatic selection. List releases with pomec versions --remote and select one with pomec use X.Y.Z")
		}
		o.requested = entries[0].Tag
	}
	v, err := version(o.requested)
	if err != nil {
		return err
	}
	if action == "update" {
		if v == current {
			fmt.Fprintf(out, "pomec v%s is up to date.\n", current)
			return nil
		}
		if compare(v, current) < 0 {
			fmt.Fprintf(out, "No newer compiler selected (current v%s). Switch with pomec use v%s.\n", current, v)
			return nil
		}
		if o.check {
			if exact {
				if _, err := m.manifest(ctx, v); err != nil {
					return err
				}
			}
			fmt.Fprintf(out, "Update available: v%s -> v%s\n", current, v)
			return nil
		}
	}
	if err := m.selectVersion(ctx, v, o); err != nil {
		return err
	}
	fmt.Fprintf(out, "Using pomec v%s (%s/pomec)\n", v, m.bin)
	return nil
}

func (m manager) list(ctx context.Context, current string, remote bool, out io.Writer) error {
	var versions []string
	preview := map[string]bool{}
	if remote {
		entries, err := m.releases(ctx, true)
		if err != nil {
			return err
		}
		for _, r := range entries {
			v := r.Tag[1:]
			versions = append(versions, v)
			preview[v] = r.Preview
		}
	} else {
		local, err := m.installed()
		if err != nil {
			return err
		}
		versions = local
	}
	if len(versions) == 0 {
		fmt.Fprintln(out, "No compiler versions found.")
	}
	for _, v := range versions {
		mark, note := " ", ""
		if current == v {
			mark = "*"
		}
		if preview[v] {
			note = " (prerelease)"
		}
		fmt.Fprintf(out, "%s v%s%s\n", mark, v, note)
	}
	return nil
}
