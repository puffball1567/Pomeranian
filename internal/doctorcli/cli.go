// Package doctorcli reports the toolchain selected for a checked build.
package doctorcli

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func Run(parent context.Context, args []string, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("doctor", args, diagnostics)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(output, "pomec %s (%s/%s)\n", buildinfo.DisplayVersion(), runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	var issues []error
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		issues = append(issues, fmt.Errorf("checked native builds require Linux x86_64"))
	}
	for _, tool := range []struct {
		name string
		path string
		flag string
	}{
		{"frontend", o.Native.Source.Frontend, "-frontend"},
		{"Koichiro", o.Native.Koichiro, "-koichiro"},
		{"C++", o.Native.CXX, "-cxx"},
	} {
		path, version, err := probe(ctx, tool.path)
		if err != nil {
			issues = append(issues, fmt.Errorf("%s (%s): %w", tool.name, tool.flag, err))
			continue
		}
		if _, err := fmt.Fprintf(output, "%s: %s (%s)\n", tool.name, version, path); err != nil {
			return err
		}
	}
	for _, path := range append(o.Native.IncludeDirs, o.Native.LibraryDirs...) {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			issues = append(issues, fmt.Errorf("native search directory is unavailable: %s", path))
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.Join(issues...)
}

func probe(parent context.Context, tool string) (path, version string, err error) {
	if tool == "" {
		return "", "", fmt.Errorf("executable not selected")
	}
	path, err = exec.LookPath(tool)
	if err != nil {
		return "", "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return "", "", ctx.Err()
	}
	if err != nil {
		return "", "", fmt.Errorf("version probe failed for %s: %w", path, err)
	}
	version, _, _ = strings.Cut(strings.TrimSpace(string(data)), "\n")
	if version == "" {
		return "", "", fmt.Errorf("version probe returned no version for %s", path)
	}
	return path, strings.TrimSpace(version), nil
}
