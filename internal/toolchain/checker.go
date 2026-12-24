package toolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const checkerVersion = buildinfo.KoichiroVersion
const checkerName = "koichiro-" + checkerVersion + "-linux-x86_64"
const checkerURL = "https://github.com/puffball1567/koichiro/releases/download/v" + checkerVersion + "/" + checkerName + ".tar.gz"
const archiveSHA = "dc90a36e5546c8c40e5e112209e88b795b817a65791b2c530a0fe29ca55b490e"
const checkerSHA = "62a23cf23860a177a84557e5d3db03d5a9f16e84fb6ffbd9d9972ea776833aba"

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

func (m manager) officialChecker(ctx context.Context) (string, error) {
	dest := filepath.Join(m.root, checkerName)
	path := filepath.Join(dest, "koichiro")
	if _, err := os.Lstat(dest); os.IsNotExist(err) {
		fmt.Fprintf(m.log, "[Koichiro] Downloading and verifying %s\n", checkerVersion)
		data, err := checkedDownload(ctx, m.fetch, checkerURL, archiveSHA, 8<<20)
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
	if hash, err := bundle.Digest(path); err != nil || hash != checkerSHA {
		return "", fmt.Errorf("invalid installed Koichiro at %s", path)
	}
	fmt.Fprintf(m.log, "[Koichiro] Verified %s executable DONE\n", checkerVersion)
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
		if name == "koichiro" {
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
	if hash, err := bundle.Digest(filepath.Join(stage, "koichiro")); err != nil || hash != checkerSHA {
		return fmt.Errorf("invalid Koichiro executable")
	}
	return nil
}
