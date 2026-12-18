package fmtcli

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"os"
	"path/filepath"
)

func readSource(path string) (string, os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > sourcecompiler.SourceLimit {
		return "", nil, fmt.Errorf("%s must be a regular source file of at most 1 MiB", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return "", nil, err
	}
	if !os.SameFile(info, actual) {
		return "", nil, fmt.Errorf("%s changed while opening it", path)
	}
	data, err := io.ReadAll(io.LimitReader(file, sourcecompiler.SourceLimit+1))
	if err != nil {
		return "", nil, err
	}
	if len(data) > sourcecompiler.SourceLimit {
		return "", nil, fmt.Errorf("%s exceeds 1 MiB", path)
	}
	return string(data), actual, nil
}

func replace(ctx context.Context, path, original, formatted string, info os.FileInfo) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".pomec-fmt-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(formatted)
	if err == nil {
		err = file.Chmod(info.Mode().Perm())
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	current, actual, err := readSource(path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, actual) || actual.Mode() != info.Mode() || current != original {
		return fmt.Errorf("%s changed while formatting it", path)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
