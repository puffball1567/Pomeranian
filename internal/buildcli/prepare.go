package buildcli

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/nativerun"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Prebuild runs only for explicit build operations, once per invocation.
func (o *Options) Prebuild(parent context.Context, log io.Writer) error {
	if len(o.Project.Scripts.Prebuild) == 0 {
		return nil
	}
	if !o.allowScripts {
		return fmt.Errorf("prebuild requires --allow-scripts")
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	for i, line := range o.Project.Scripts.Prebuild {
		cmd := exec.CommandContext(ctx, "/bin/sh", "-ec", line)
		cmd.Dir = filepath.Dir(o.Project.Path)
		cmd.Stdout, cmd.Stderr = log, log
		cmd.WaitDelay = time.Second
		nativerun.ConfigureProcess(cmd, nil, nil, nil)
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			return fmt.Errorf("prebuild step %d: %w", i+1, err)
		}
	}
	return nil
}

// PrepareInputs resolves files after prebuild so generated bridges are included.
// A generated catalog is private to this target and shares its defines and paths.
func (o *Options) PrepareInputs(ctx context.Context, log io.Writer) (func(), error) {
	noop := func() {}
	c := o.Project
	n := &o.Native
	if len(c.Native.CPP.Sources) > 0 {
		sources, err := c.Expand(c.Native.CPP.Sources, true)
		if err != nil {
			return noop, err
		}
		for _, path := range sources {
			switch filepath.Ext(path) {
			case ".cpp", ".cc", ".cxx":
			default:
				return noop, fmt.Errorf("native.cpp.sources expects C++ files: %s", path)
			}
		}
		n.CPPSources = sources
		n.ProtectedInputs = append(n.ProtectedInputs, sources...)
	}
	if b := c.Native.Bindings; b != nil && !o.overrideBindings {
		plan := c.FilePath(b.Plan)
		args := []string{"-plan", plan}
		if n.CXX != "" {
			args = append(args, "-clang", n.CXX)
		}
		for _, dir := range n.IncludeDirs {
			args = append(args, "-I", dir)
		}
		for _, def := range n.Source.CPPDefines {
			args = append(args, "-D", def)
		}
		var buf bytes.Buffer
		if err := bindingcli.RunNamed(ctx, "pomec bindings", args, &buf, log); err != nil {
			return noop, fmt.Errorf("native bindings: %w", err)
		}
		dir, err := os.MkdirTemp("", "pomec-catalog-")
		if err != nil {
			return noop, err
		}
		cleanup := func() { os.RemoveAll(dir) }
		n.Source.CPPBindings = filepath.Join(dir, "bindings.json")
		n.ProtectedInputs = append(n.ProtectedInputs, plan)
		if err := os.WriteFile(n.Source.CPPBindings, buf.Bytes(), 0600); err != nil {
			cleanup()
			return noop, err
		}
		return cleanup, nil
	}
	return noop, nil
}
