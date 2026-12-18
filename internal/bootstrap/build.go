// Package bootstrap builds a checked, self-contained Pomeranian command bundle.
package bootstrap

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

type Options struct {
	Root     string
	Output   string
	Koichiro string
	CXX      string
	Go       string
	Jobs     int
}

// Build keeps all generated files in staging until verification and every build
// succeeds. It never downloads tools or overwrites an existing output bundle.
func Build(ctx context.Context, o Options, log io.Writer) error {
	log = &buildLog{output: log}
	if o.Jobs < 0 {
		return fmt.Errorf("negative frontend job count")
	}
	root, err := filepath.Abs(o.Root)
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return fmt.Errorf("repository root: %w", err)
	}
	if o.Output == "" {
		o.Output = filepath.Join(root, "build", "pomeranian")
	}
	output, err := filepath.Abs(o.Output)
	if err != nil {
		return err
	}
	if _, err = os.Lstat(output); err == nil {
		return fmt.Errorf("output already exists; choose a new -out directory")
	} else if !os.IsNotExist(err) {
		return err
	}
	if o.Koichiro == "" {
		o.Koichiro = "koichiro"
	}
	if o.CXX == "" {
		o.CXX = "clang++"
	}
	if o.Go == "" {
		o.Go = "go"
	}
	path, err := exec.LookPath(o.Koichiro)
	if err != nil {
		return fmt.Errorf("Koichiro executable %q: %w; install Koichiro on PATH or select it with -koichiro", o.Koichiro, err)
	}
	if o.Koichiro, err = filepath.Abs(path); err != nil {
		return err
	}
	for _, tool := range []*string{&o.CXX, &o.Go} {
		path, err := exec.LookPath(*tool)
		if err != nil {
			return err
		}
		*tool, err = filepath.Abs(path)
		if err != nil {
			return err
		}
	}
	sources, err := filepath.Glob(filepath.Join(root, "frontend", "cpp", "*.cpp"))
	if err != nil || len(sources) == 0 {
		return fmt.Errorf("frontend implementation missing: %v", err)
	}
	before, err := bundle.SourceDigests(root)
	if err != nil {
		return err
	}
	toolsBefore, err := toolDigests(o)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(output), ".pomeranian-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	scratch, err := os.MkdirTemp("", "pomeranian-bootstrap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	gateCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	stopProgress := reportActivity(log, fmt.Sprintf("Koichiro checking %d frontend translation units", len(sources)), 15*time.Second)
	summary, err := koichirogate.Verify(gateCtx, koichirogate.Options{Tool: o.Koichiro, Files: sources, WorkDir: scratch, ClangFlags: []string{"-std=c++20", "-I" + filepath.Join(root, "frontend", "cpp")}})
	stopProgress()
	cancel()
	if err != nil {
		return err
	}
	fmt.Fprintln(log, summary)
	command := func(tool string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, tool, args...)
		cmd.Dir = root
		cmd.Stderr = log
		if tool == o.Go {
			cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
		}
		return cmd
	}
	run := func(tool string, args ...string) error {
		cmd := command(tool, args...)
		cmd.Stdout = log
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build %s: %w", filepath.Base(tool), err)
		}
		return nil
	}
	if err = stageLicenses(root, stage, func(args ...string) ([]byte, error) {
		return command(o.Go, args...).Output()
	}); err != nil {
		return err
	}
	flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O1", "-gdwarf-4"}
	inputs := sources
	if o.Jobs > 1 {
		fmt.Fprintf(log, "Building checked C++ frontend (%d translation units)...\n", len(sources))
		inputs, err = compileObjects(ctx, o, root, scratch, sources, flags, log)
		if err != nil {
			return err
		}
	}
	phase := "Linking C++ frontend"
	if o.Jobs <= 1 {
		phase = fmt.Sprintf("Compiling and linking C++ frontend (%d translation units)", len(sources))
	}
	stopProgress = reportActivity(log, phase, 15*time.Second)
	args := append(append([]string{}, flags...), inputs...)
	args = append(args, "-o", filepath.Join(stage, "pomeranian-frontend"))
	err = run(o.CXX, args...)
	stopProgress()
	if err != nil {
		return err
	}
	for _, name := range []string{buildinfo.CompilerCommand, "pomeranian-bindings"} {
		fmt.Fprintln(log, "Building", name+"...")
		if err = run(o.Go, "build", "-buildvcs=false", "-trimpath", "-ldflags=-X="+buildinfo.ModulePath+"/internal/buildinfo.Version="+buildinfo.Version, "-o", filepath.Join(stage, name), "./tools/"+name); err != nil {
			return err
		}
	}
	after, err := bundle.SourceDigests(root)
	if err != nil {
		return err
	}
	if !bundle.SameDigests(before, after) {
		return fmt.Errorf("source inventory changed during verification/build; retry with stable inputs")
	}
	toolsAfter, err := toolDigests(o)
	if err != nil {
		return err
	}
	if !bundle.SameDigests(toolsBefore, toolsAfter) {
		return fmt.Errorf("build tools changed during verification/build")
	}
	if err = writeManifest(stage, before, toolsBefore, flags, summary); err != nil {
		return err
	}
	if err = writeToolDefaults(stage, o); err != nil {
		return err
	}
	// Check once more just before rename; another bundle must not be replaced.
	if _, err = os.Lstat(output); err == nil {
		return fmt.Errorf("output appeared during build")
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(stage, output); err != nil {
		return err
	}
	fmt.Fprintln(log, "Built Pomeranian", buildinfo.Version, "in", output)
	return nil
}
