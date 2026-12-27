package toolchain

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

func (m manager) uninstall(ctx context.Context, args []string, out io.Writer) error {
	f := flag.NewFlagSet("self uninstall", flag.ContinueOnError)
	f.SetOutput(m.log)
	yes := f.Bool("yes", false, "skip the confirmation prompt")
	dry := f.Bool("dry-run", false, "show what would be removed without making changes")
	var target string
	f.Func("version", "remove only one inactive compiler version", func(s string) error {
		v, err := version(s)
		if err == nil {
			target = v
		}
		return err
	})
	f.Usage = func() {
		fmt.Fprintln(m.log, "Usage: pomec self uninstall [--version vX.Y.Z] [--dry-run] [--yes]\nBy default remove the launcher, all managed compilers and the bundled Koichiro.")
		f.PrintDefaults()
	}
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("use --version vX.Y.Z to remove one inactive compiler")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("compiler removal currently supports Linux x86-64")
	}
	if _, err := os.Lstat(m.root); os.IsNotExist(err) && target == "" {
		fmt.Fprintln(out, "No managed pomec installation found.")
		return nil
	}
	lock, err := lockInstall(m.bin)
	if err != nil {
		return err
	}
	defer lock.Close()
	plan, err := m.planRemoval(target)
	if err != nil {
		return err
	}
	for _, path := range plan.kept {
		fmt.Fprintf(out, "Keep %q\n", path)
	}
	for _, path := range plan.files {
		switch {
		case *dry:
			fmt.Fprintf(out, "Would remove %q\n", path)
		case filepath.Base(path) == inventoryFile:
			fmt.Fprintf(out, "Remove managed files in %q\n", filepath.Dir(path))
		case filepath.Dir(path) == m.bin || path == filepath.Join(m.root, "current"):
			fmt.Fprintf(out, "Remove %q\n", path)
		}
	}
	if *dry {
		return nil
	}
	if !*yes {
		fmt.Fprint(m.log, "Proceed with removal? [y/N] ")
		if m.in == nil {
			return fmt.Errorf("confirmation required, use --yes for noninteractive removal")
		}
		answer, err := bufio.NewReader(m.in).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
		default:
			fmt.Fprintln(out, "Cancelled.")
			return nil
		}
		// Files might have changed while waiting for confirmation.
		again, err := m.planRemoval(target)
		if err != nil {
			return err
		}
		if !slices.Equal(plan.files, again.files) || !slices.Equal(plan.dirs, again.dirs) || !slices.Equal(plan.kept, again.kept) {
			return fmt.Errorf("installation changed during confirmation, retry removal")
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, path := range plan.files {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove managed file: %w", err)
		}
	}
	for _, path := range plan.dirs {
		if err := os.Remove(path); err != nil && !errors.Is(err, syscall.ENOTEMPTY) {
			return err
		}
	}
	if target != "" {
		fmt.Fprintf(out, "Removed pomec v%s.\n", target)
	} else {
		fmt.Fprintln(out, "Removed the managed pomec installation.")
	}
	return nil
}

func (m manager) planRemoval(target string) (removal, error) {
	var plan removal
	root, err := os.Lstat(m.root)
	if err != nil || !root.IsDir() {
		return plan, fmt.Errorf("invalid compiler directory %s", m.root)
	}
	if err := m.checkLauncher(); err != nil {
		return plan, err
	}
	current, err := m.active()
	if err != nil {
		return plan, err
	}
	if target != "" {
		if current == target {
			return plan, fmt.Errorf("v%s is active. Switch with pomec use first or omit --version to uninstall everything", target)
		}
		if err := plan.inspect(filepath.Join(m.root, target)); err != nil {
			return plan, err
		}
		return plan, nil
	}
	versions, err := m.installed()
	if err != nil {
		return plan, err
	}
	if current != "" && !slices.Contains(versions, current) {
		return plan, fmt.Errorf("unrecognized active compiler v%s", current)
	}
	for _, v := range versions {
		if err := plan.inspect(filepath.Join(m.root, v)); err != nil {
			return plan, err
		}
	}
	entries, err := os.ReadDir(m.root)
	if err != nil {
		return plan, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !isCheckerDirectory(entry.Name()) {
			continue
		}
		checker := filepath.Join(m.root, entry.Name())
		if _, err := os.Lstat(filepath.Join(checker, inventoryFile)); err == nil {
			if err := plan.inspect(checker); err != nil {
				return plan, err
			}
		} else {
			plan.kept = append(plan.kept, checker)
		}
	}
	if current != "" {
		plan.files = append(plan.files, filepath.Join(m.root, "current"))
	}
	launcher := filepath.Join(m.bin, "pomec")
	if _, err := os.Lstat(launcher); err == nil {
		plan.files = append(plan.files, launcher)
	}
	plan.dirs = append(plan.dirs, m.root)
	return plan, nil
}
