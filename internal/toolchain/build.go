package toolchain

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
)

const managedCheckerBootstrap = "tools/pomeranian-bootstrap/managed_checker.go"

func buildCommand(ctx context.Context, dir string, log io.Writer, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stderr = log
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local", "GIT_TERMINAL_PROMPT=0")
	return cmd
}

func run(ctx context.Context, dir string, log io.Writer, name string, args ...string) error {
	cmd := buildCommand(ctx, dir, log, name, args...)
	cmd.Stdout = log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Build with the target release's own bootstrap so its gate and inventory
// describe exactly the compiler that will be installed.
func (m manager) build(ctx context.Context, stage, source, v string, jobs int) error {
	if compare(v, "0.3.0") < 0 {
		return fmt.Errorf("use --from with a trusted local bundle for releases before v0.3.0")
	}
	for _, name := range []string{"go", "clang++"} {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("source installation requires %s on PATH: %w", name, err)
		}
	}
	var remote *bundle.Manifest
	if source == "" {
		fmt.Fprintf(m.log, "[source] Checking the v%s release manifest\n", v)
		manifest, err := m.manifest(ctx, v)
		if err != nil {
			return err
		}
		remote = &manifest
		work, err := os.MkdirTemp("", "pomec-source-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)
		source = filepath.Join(work, "source")
		fmt.Fprintf(m.log, "[source] Fetching the v%s source tag\n", v)
		if err := run(ctx, work, m.log, "git", "clone", "--quiet", "--depth=1", "--branch", "v"+v, "https://github.com/"+repo+".git", source); err != nil {
			return err
		}
		fmt.Fprintln(m.log, "[source] Verifying the source inventory")
		if err := manifest.VerifySources(source); err != nil {
			return err
		}
		fmt.Fprintln(m.log, "[source] Verified release sources DONE")
	}
	// Older releases use a different module path. Read the selected source's
	// path so Go stamps the version in that release's buildinfo package.
	module, err := buildCommand(ctx, source, m.log, "go", "list", "-m", "-f={{.Path}}").Output()
	if err != nil {
		return fmt.Errorf("read source module path: %w", err)
	}
	modulePath := strings.TrimSpace(string(module))
	// The selected bootstrap owns its Koichiro pin. Published sources have
	// already been checked against the release inventory.
	checkerFlag, checkerPath := "-managed-checker-cache", m.root
	if _, err := os.Stat(filepath.Join(source, managedCheckerBootstrap)); os.IsNotExist(err) {
		// Historical bootstraps require an explicit checker path.
		checkerFlag = "-koichiro"
		checkerPath, err = m.checker(ctx)
		if err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("inspect target bootstrap: %w", err)
	}
	args := []string{"run", "-buildvcs=false", "-ldflags=-X=" + modulePath + "/internal/buildinfo.Version=" + v, "./tools/pomeranian-bootstrap", checkerFlag, checkerPath, "-out", stage}
	args = append(args, "-jobs", fmt.Sprint(jobs))
	fmt.Fprintf(m.log, "[build] Starting the v%s source bootstrap\n", v)
	if err := run(ctx, source, m.log, "go", args...); err != nil {
		return err
	}
	if remote != nil {
		built, _, err := bundle.Read(stage)
		if err != nil {
			return err
		}
		if !bundle.SameDigests(remote.SourceFiles, built.SourceFiles) {
			return fmt.Errorf("built sources differ from the published manifest")
		}
	}
	return nil
}

func copyBundle(source, dest string) error {
	// Copy only the compiler, its configuration and license materials.
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	files := []string{"pomec", "pomeranian-bindings", "pomeranian-frontend", "build-manifest.json", projectconfig.BundleToolsFilename, "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md", "licenses", "docs"}
	if _, err := os.Lstat(filepath.Join(source, projectconfig.LocalToolsFilename)); err == nil {
		files = append(files, projectconfig.LocalToolsFilename)
	} else if !os.IsNotExist(err) {
		return err
	}
	for _, name := range files {
		path := filepath.Join(source, name)
		err := filepath.WalkDir(path, func(file string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(source, file)
			if err != nil {
				return err
			}
			target := filepath.Join(dest, rel)
			if entry.IsDir() {
				return os.Mkdir(target, 0755)
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("unexpected file in bundle: %s", rel)
			}
			mode := os.FileMode(0644)
			if rel == "pomec" || rel == "pomeranian-bindings" || rel == "pomeranian-frontend" {
				mode = 0755
			} else if rel == projectconfig.LocalToolsFilename {
				mode = 0600
			}
			return copyFile(file, target, mode)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}
