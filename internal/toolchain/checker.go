package toolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
)

const checkerPrefix = "koichiro-"
const checkerSuffix = "-linux-x86_64"
const checkerArchiveLimit = 16 << 20

var checkerRelease = buildinfo.DefaultKoichiroRelease()
var checkerVersion = checkerRelease.Version
var checkerName = checkerPrefix + checkerVersion + checkerSuffix
var checkerURL = "https://github.com/puffball1567/koichiro/releases/download/v" + checkerVersion + "/" + checkerName + ".tar.gz"

var checkerExecutables = map[string]string{
	"koichiro":   checkerRelease.LinuxAMD64.Executables.Koichiro,
	"koichiro-c": checkerRelease.LinuxAMD64.Executables.Frontend,
}

// Older compiler bundles can still use their original checker side by side.
func isCheckerDirectory(name string) bool {
	v, ok := strings.CutPrefix(name, checkerPrefix)
	if !ok {
		return false
	}
	v, ok = strings.CutSuffix(v, checkerSuffix)
	return ok && numeric.MatchString(v)
}

func (m manager) checker(ctx context.Context) (string, error) {
	path := os.Getenv("KIR_KOICHIRO")
	if path == "" {
		var err error
		path, err = m.officialChecker(ctx)
		if err != nil {
			return "", err
		}
	} else {
		var err error
		path, err = exec.LookPath(path)
		if err != nil {
			return "", err
		}
		path, err = filepath.Abs(path)
		if err != nil {
			return "", err
		}
	}
	output, err := exec.CommandContext(ctx, path, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("run Koichiro (requires libclang): %w: %s", err, output)
	}
	fields := strings.Fields(string(output))
	if len(fields) < 2 || fields[0] != "koichiro" || fields[1] != checkerVersion {
		return "", fmt.Errorf("expected Koichiro %s, got %s", checkerVersion, output)
	}
	return path, nil
}

// BootstrapChecker resolves the checker pinned by the compiler being built.
// The caller holds the installation lock for the managed cache.
func BootstrapChecker(ctx context.Context, cache string, log io.Writer) (string, error) {
	if !filepath.IsAbs(cache) {
		return "", fmt.Errorf("managed checker cache must be absolute")
	}
	if info, err := os.Lstat(cache); err != nil || !info.IsDir() {
		return "", fmt.Errorf("invalid managed checker cache %s", cache)
	}
	return (manager{root: cache, fetch: download, log: log}).checker(ctx)
}

func (m manager) officialChecker(ctx context.Context) (string, error) {
	dest := filepath.Join(m.root, checkerName)
	path := filepath.Join(dest, "koichiro")
	if _, err := os.Lstat(dest); os.IsNotExist(err) {
		fmt.Fprintf(m.log, "[Koichiro] Downloading and verifying %s\n", checkerVersion)
		data, err := checkedDownload(ctx, m.fetch, checkerURL, checkerRelease.LinuxAMD64.ArchiveSHA256, checkerArchiveLimit)
		if err != nil {
			return "", err
		}
		stage, err := os.MkdirTemp(m.root, ".checker-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(stage)
		if err := extractChecker(data, stage); err != nil {
			return "", err
		}
		if err := recordInstall(stage, checkerName); err != nil {
			return "", err
		}
		if err := os.Rename(stage, dest); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	if err := verifyCheckerExecutables(dest); err != nil {
		return "", err
	}
	fmt.Fprintf(m.log, "[Koichiro] Verified %s executables DONE\n", checkerVersion)
	return path, nil
}

func extractChecker(data []byte, stage string) error {
	gzipReader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer gzipReader.Close()
	reader := tar.NewReader(io.LimitReader(gzipReader, 32<<20))
	for {
		entry, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if entry.Typeflag == tar.TypeDir {
			continue
		}
		name, ok := strings.CutPrefix(entry.Name, checkerName+"/")
		if !ok || entry.Typeflag != tar.TypeReg || !bundle.ValidPath(name) || entry.Size > 16<<20 {
			return fmt.Errorf("unexpected Koichiro archive entry %q", entry.Name)
		}
		path := filepath.Join(stage, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		mode := os.FileMode(0644)
		if _, executable := checkerExecutables[name]; executable {
			mode = 0755
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, content, mode); err != nil {
			return err
		}
	}
	return verifyCheckerExecutables(stage)
}

func verifyCheckerExecutables(dir string) error {
	for name, expected := range checkerExecutables {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			return fmt.Errorf("missing or invalid Koichiro executable at %s", path)
		}
		if hash, err := bundle.Digest(path); err != nil || hash != expected {
			return fmt.Errorf("invalid Koichiro executable at %s", path)
		}
	}
	return nil
}
