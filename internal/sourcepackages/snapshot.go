package sourcepackages

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/nativecompat"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
)

const archiveLimit = 128 << 20
const fileLimit = 1 << 20
const packageFileCount = 1024

func retainedFile(name string) bool {
	if nativecompat.IsBuildFile(name) || sourcePath(name) || name == manifestName || name == nativecompat.Filename || name == nativecompat.DatabaseName {
		return true
	}
	base := strings.ToUpper(path.Base(name))
	return base == "LICENSE" || base == "COPYING" || base == "NOTICE" ||
		strings.HasPrefix(base, "LICENSE.") || strings.HasPrefix(base, "COPYING.") || strings.HasPrefix(base, "NOTICE.")
}

// Restoring an older lock must reproduce the files it originally covered.
type snapshotMetadata struct {
	manifest, compatibility, database bool
	buildFiles                        bool
}

func unpackGit(ctx context.Context, bare, commit, dest string, metadata snapshotMetadata) error {
	cmd := gitCommand(ctx, "-C", bare, "archive", "--format=tar", commit)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	err = unpackSources(dest, &io.LimitedReader{R: pipe, N: archiveLimit}, metadata)
	pipe.Close()
	waitErr := cmd.Wait()
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		return fmt.Errorf("Git archive failed: %w", waitErr)
	}
	return nil
}

func unpackSources(dest string, input *io.LimitedReader, metadata snapshotMetadata) error {
	archive := tar.NewReader(input)
	count := 0
	for {
		header, err := archive.Next()
		if err == io.EOF {
			if input.N == 0 {
				return fmt.Errorf("source package archive exceeds 128 MiB")
			}
			// Consume Git's trailing tar padding before waiting for the producer.
			_, err = io.Copy(io.Discard, input)
			return err
		}
		if err != nil {
			return fmt.Errorf("read Git archive: %w", err)
		}
		if header.Typeflag == tar.TypeDir || !retainedFile(header.Name) ||
			(nativecompat.IsBuildFile(header.Name) && !metadata.buildFiles) ||
			(header.Name == manifestName && !metadata.manifest) ||
			(header.Name == nativecompat.Filename && !metadata.compatibility) ||
			(header.Name == nativecompat.DatabaseName && !metadata.database) {
			continue
		}
		if !bundle.ValidPath(header.Name) || strings.ContainsAny(header.Name, "\x00\r\n") ||
			header.Typeflag != tar.TypeReg || header.Size > fileLimit || count == packageFileCount {
			return fmt.Errorf("invalid source package file: %q", header.Name)
		}
		count++
		target := filepath.Join(dest, filepath.FromSlash(header.Name))
		if err = os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, err = io.Copy(file, archive)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
}

func snapshotDigest(directory, entry string) (string, error) {
	hash := sha256.New()
	found, count := false, 0
	err := filepath.WalkDir(directory, func(filename string, item fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if item.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(directory, filename)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		info, err := item.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > fileLimit || !retainedFile(name) || count == packageFileCount {
			return fmt.Errorf("invalid installed source file: %q", name)
		}
		count++
		found = found || name == entry
		digest, err := bundle.Digest(filename)
		if err != nil {
			return err
		}
		fmt.Fprintf(hash, "%s\x00%s\x00", name, digest)
		return nil
	})
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("package entry %q was not found", entry)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func verifySnapshot(directory string, dep dependency) error {
	digest, err := snapshotDigest(directory, dep.Entry)
	if err != nil {
		return err
	}
	if digest != dep.Tree {
		return fmt.Errorf("installed source package checksum differs from the package lock")
	}
	declared, err := nativecompat.ReadPackage(directory)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(declared, dep.Compatibility) {
		return fmt.Errorf("native compatibility metadata differs from the package lock")
	}
	return nil
}
