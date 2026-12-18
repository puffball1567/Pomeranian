// Package nativerun executes a freshly checked native build without retaining it.
package nativerun

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

type Options struct {
	Env          map[string]string
	Build        nativebuild.Options
	BuildTimeout time.Duration
	RunTimeout   time.Duration
	Args         []string
}

// ProgramExit distinguishes an ordinary program status from a compiler error.
// The CLI returns this status without printing a redundant compiler diagnostic.
type ProgramExit struct{ Code int }

func (e *ProgramExit) Error() string { return fmt.Sprintf("program exited with status %d", e.Code) }

func Run(parent context.Context, o Options, input io.Reader, output, diagnostics io.Writer) error {
	if err := parent.Err(); err != nil {
		return err
	}
	if o.Build.Output != "" || o.BuildTimeout <= 0 || o.RunTimeout < 0 {
		return fmt.Errorf("run requires a private output, positive build deadline and nonnegative execution deadline")
	}
	work, err := os.MkdirTemp("", "pomec-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	o.Build.Output = filepath.Join(work, "program")
	buildCtx, cancelBuild := context.WithTimeout(parent, o.BuildTimeout)
	err = nativebuild.Build(buildCtx, o.Build, diagnostics)
	cancelBuild()
	if err != nil {
		return err
	}
	runCtx := parent
	if o.RunTimeout != 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(parent, o.RunTimeout)
		defer cancel()
	}
	cmd := exec.CommandContext(runCtx, o.Build.Output, o.Args...)
	cmd.Env = childEnvironment(o.Build.RuntimeLibraryDirs, o.Env)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = input, output, diagnostics
	cmd.WaitDelay = time.Second
	ConfigureProcess(cmd, input, output, diagnostics)
	if err = cmd.Run(); err == nil {
		return nil
	}
	if runCtx.Err() != nil {
		return fmt.Errorf("program execution: %w", runCtx.Err())
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code := exit.ExitCode()
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			code = 128 + int(status.Signal())
		}
		return &ProgramExit{Code: code}
	}
	return fmt.Errorf("program execution: %w", err)
}
