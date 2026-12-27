package toolchain

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type manager struct {
	bin, root     string
	moduleVersion string
	fetch         fetchFunc
	log           io.Writer
	in            io.Reader
}

func newManager(log io.Writer) (manager, error) {
	bin := os.Getenv("POMEC_BIN")
	if bin == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return manager{}, err
		}
		bin = filepath.Join(home, ".local", "bin")
	}
	if !filepath.IsAbs(bin) {
		return manager{}, fmt.Errorf("POMEC_BIN must be absolute")
	}
	bin = filepath.Clean(bin)
	return manager{bin: bin, root: filepath.Join(bin, "pomec-releases"), moduleVersion: buildinfo.ModuleVersion(), fetch: download, log: log}, nil
}

// Keep the selector callable even when the selected compiler predates it.
func (m manager) launcher() []byte {
	quoted := "'" + strings.ReplaceAll(m.bin, "'", "'\\''") + "'"
	return []byte(`#!/bin/sh
# Pomeranian compiler selector
export POMEC_BIN=` + quoted + `
case "${1-}" in
  self|versions|use) tool=manager ;;
  help) case "${2-}" in self|versions|use) tool=manager ;; *) tool=pomec ;; esac ;;
  *) tool=pomec ;;
esac
exec "$POMEC_BIN/pomec-releases/current/$tool" "$@"
`)
}

func (m manager) checkLauncher() error {
	path := filepath.Join(m.bin, "pomec")
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() || info.Size() != int64(len(m.launcher())) {
			return fmt.Errorf("refusing to replace existing %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(data, m.launcher()) {
			return fmt.Errorf("refusing to replace existing %s", path)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (m manager) preflight() error {
	if err := m.checkLauncher(); err != nil {
		return err
	}
	if err := os.MkdirAll(m.root, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(m.root)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("invalid compiler directory %s", m.root)
	}
	_, err = m.active()
	return err
}

func receipt(dir string) ([]byte, error) {
	h := sha256.New()
	for _, name := range []string{"build-manifest.json", projectconfig.BundleToolsFilename, "manager"} {
		digest, err := bundle.Digest(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		fmt.Fprintln(h, digest)
	}
	return []byte(fmt.Sprintf("%x\n", h.Sum(nil))), nil
}

func verify(dir, v string) error {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("invalid compiler directory for v%s", v)
	}
	expected, err := os.ReadFile(filepath.Join(dir, "receipt"))
	if err != nil {
		return err
	}
	actual, err := receipt(dir)
	if err != nil {
		return err
	}
	if !bytes.Equal(expected, actual) {
		return fmt.Errorf("compiler receipt mismatch for v%s", v)
	}
	manifest, _, err := bundle.Read(dir)
	if err != nil {
		return err
	}
	if manifest.Version != v || manifest.Host != "linux/amd64" || manifest.CompilerName() != "pomec" {
		return fmt.Errorf("unexpected compiler manifest for v%s", v)
	}
	if err := manifest.VerifyArtifacts(dir); err != nil {
		return err
	}
	for name := range manifest.Artifacts {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.Mode()&0111 == 0 {
			return fmt.Errorf("missing executable %s", name)
		}
	}
	settings, err := projectconfig.Read(filepath.Join(dir, projectconfig.BundleToolsFilename))
	if err != nil {
		return err
	}
	for name, path := range map[string]*string{"koichiro": settings.Tools.Koichiro, "cxx": settings.Tools.CXX} {
		if path == nil || !filepath.IsAbs(*path) {
			return fmt.Errorf("missing absolute %s path", name)
		}
		if got, err := bundle.Digest(*path); err != nil || got != manifest.Tools[name] {
			return fmt.Errorf("missing or changed %s for v%s at %s", name, v, *path)
		}
	}
	if expected, ok := manifest.Tools["koichiro-c"]; ok {
		path, err := koichirogate.Companion(*settings.Tools.Koichiro)
		if err != nil {
			return fmt.Errorf("locate koichiro-c for v%s: %w", v, err)
		}
		if got, err := bundle.Digest(path); err != nil || got != expected {
			return fmt.Errorf("missing or changed koichiro-c for v%s", v)
		}
	}
	return nil
}

func (m manager) prepare(ctx context.Context, work, v string, o options) error {
	dir := filepath.Join(work, "bundle")
	if o.from != "" {
		if err := copyBundle(o.from, dir); err != nil {
			return err
		}
	} else if err := m.build(ctx, dir, o.source, v, o.jobs); err != nil {
		return err
	}
	selector := filepath.Join(dir, "manager")
	if compare(v, "0.3.1") < 0 {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if err := copyFile(exe, selector, 0755); err != nil {
			return err
		}
	} else if err := os.Link(filepath.Join(dir, "pomec"), selector); err != nil {
		return err
	}
	data, err := receipt(dir)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "receipt"), data, 0600); err != nil {
		return err
	}
	fmt.Fprintf(m.log, "[install] Verifying the v%s compiler bundle\n", v)
	if err := verify(dir, v); err != nil {
		return err
	}
	if err := probe(ctx, dir, v); err != nil {
		return err
	}
	fmt.Fprintf(m.log, "[install] Verified the v%s compiler bundle DONE\n", v)
	if err := recordInstall(dir, v); err != nil {
		return err
	}
	return os.Rename(dir, filepath.Join(m.root, v))
}

func probe(ctx context.Context, dir, v string) error {
	for _, arg := range []string{"version", "doctor"} {
		cmd := exec.CommandContext(ctx, filepath.Join(dir, "pomec"), arg)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "KIR_KOICHIRO=")
		data, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("pomec %s failed: %w: %s", arg, err, data)
		}
		if arg == "version" && strings.TrimSpace(string(data)) != "pomec "+v {
			return fmt.Errorf("unexpected pomec version for v%s", v)
		}
	}
	return nil
}

func (m manager) selectVersion(ctx context.Context, v string, o options) error {
	if o.offline {
		if _, err := os.Lstat(filepath.Join(m.root, v)); err != nil {
			return fmt.Errorf("v%s is not installed: %w", v, err)
		}
	}
	if err := m.preflight(); err != nil {
		return err
	}
	lock, err := lockInstall(m.bin)
	if err != nil {
		return err
	}
	defer lock.Close()
	work, err := os.MkdirTemp(m.root, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	dir := filepath.Join(m.root, v)
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		if o.offline {
			return fmt.Errorf("v%s is not installed", v)
		}
		if err := m.prepare(ctx, work, v, o); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		if err := verify(dir, v); err != nil {
			return err
		}
		if o.source != "" {
			retained, _, err := bundle.Read(dir)
			if err != nil {
				return err
			}
			if err := retained.VerifySources(o.source); err != nil {
				return fmt.Errorf("v%s already installed with different sources: %w", v, err)
			}
		}
		if o.from != "" {
			incomingManifest, incoming, err := bundle.Read(o.from)
			if err != nil {
				return err
			}
			if err := incomingManifest.VerifyArtifacts(o.from); err != nil {
				return err
			}
			_, retained, err := bundle.Read(dir)
			if err != nil {
				return err
			}
			if !bytes.Equal(incoming, retained) {
				return fmt.Errorf("a different build of v%s is already installed", v)
			}
		}
		if err := probe(ctx, dir, v); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	link := filepath.Join(work, "current")
	if err := os.Symlink(v, link); err != nil {
		return err
	}
	launcher := filepath.Join(m.bin, "pomec")
	if _, err := os.Lstat(launcher); os.IsNotExist(err) {
		tmp := filepath.Join(work, "launcher")
		if err := os.WriteFile(tmp, m.launcher(), 0755); err != nil {
			return err
		}
		if err := os.Link(tmp, launcher); err != nil {
			return err
		}
	}
	return os.Rename(link, filepath.Join(m.root, "current"))
}
