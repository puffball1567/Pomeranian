package sourcecompiler

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
	"io"
	"os"
	"os/exec"
)

type boundedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (b *boundedBuffer) Len() int       { return b.buffer.Len() }
func (b *boundedBuffer) Bytes() []byte  { return b.buffer.Bytes() }
func (b *boundedBuffer) String() string { return b.buffer.String() }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, fmt.Errorf("frontend output exceeds %d bytes", b.limit)
	}
	return b.buffer.Write(p)
}

func readBindings(path string) (*cppbindings.Catalog, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("C++ bindings: %w", err)
	}
	defer file.Close()
	return cppbindings.Decode(file)
}

func runFrontend(ctx context.Context, o Options, input io.Reader, catalog *cppbindings.Catalog, extra []string) ([]byte, error) {
	var source []byte
	if o.SourceFile == "" {
		if input == nil {
			return nil, fmt.Errorf("source reader is required without a filename")
		}
		var err error
		source, err = io.ReadAll(io.LimitReader(input, SourceLimit+1))
		if err != nil {
			return nil, err
		}
		if len(source) > SourceLimit {
			return nil, fmt.Errorf("source exceeds 1 MiB limit")
		}
	}
	args := append([]string{}, extra...)
	if o.SourceFile != "" {
		args = append(args, "--source-file", o.SourceFile)
	}
	if o.ModuleRoot != "" {
		args = append(args, "--module-root", o.ModuleRoot)
	}
	packages, release, err := sourcepackages.Open(ctx, o.PackageProject)
	if err != nil {
		return nil, err
	}
	defer release()
	for _, dependency := range packages {
		args = append(args, "--source-package-edge", dependency.Importer, dependency.Name, dependency.Scope, dependency.Root, dependency.Entry)
	}
	if catalog != nil {
		prelude, err := catalog.Prelude()
		if err != nil {
			return nil, err
		}
		temporary, err := os.CreateTemp("", "kir-cpp-bindings-*.prelude")
		if err != nil {
			return nil, err
		}
		defer os.Remove(temporary.Name())
		_, writeErr := temporary.Write(prelude)
		closeErr := temporary.Close()
		if writeErr != nil {
			return nil, writeErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		args = append(args, "--cpp-prelude", temporary.Name())
	}
	if o.DataModel != "" {
		args = append(args, "--data-model", o.DataModel)
	}
	if o.PointerBits != 0 {
		args = append(args, "--pointer-bits", fmt.Sprint(o.PointerBits))
	}
	if o.Library != "" {
		args = append(args, "--library")
	}
	cmd := exec.CommandContext(ctx, o.Frontend, args...)
	cmd.Stdin = bytes.NewReader(source)
	out := boundedBuffer{limit: outputLimit}
	diagnostic := boundedBuffer{limit: SourceLimit}
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("frontend: %w", ctx.Err())
		}
		return nil, fmt.Errorf("frontend failed: %w: %s", err, diagnostic.String())
	}
	return out.Bytes(), ctx.Err()
}
