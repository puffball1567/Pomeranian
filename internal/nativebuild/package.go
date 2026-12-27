package nativebuild

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type PackageTools struct {
	CShared                           bool
	CMake, Ninja, VcpkgRoot, Manifest string
	Dependencies                      []string
}

// Package builds a static C++ library or a shared C interface and installs a relocatable CMake target.
func Package(ctx context.Context, o Options, tools PackageTools, log io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !packageName.MatchString(o.Source.Library) {
		return fmt.Errorf("library package name must be a single C++ identifier")
	}
	if len(o.LibraryDirs) != 0 || len(o.Libraries) != 0 {
		return fmt.Errorf("library packages require CMake imported targets instead of libraryDirs or libraries")
	}
	o.Source.Emit, o.Object = "cpp", true
	if err := o.prepare(true, false); err != nil {
		return err
	}
	if err := requireNewPrefix(o.Output); err != nil {
		return err
	}
	config, err := tools.configureOptions(o.CXX)
	if err != nil {
		return err
	}
	targets, err := parseTargets(tools.Dependencies)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(o.Output), 0755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(o.Output), ".pomec-package-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	implementation, headers, err := sourcecompiler.GenerateLibraryForNativeCheck(ctx, o.Source)
	if err != nil {
		return err
	}
	if tools.CShared && len(headers.CSymbols) == 0 {
		return fmt.Errorf("--c-shared requires at least one export c function")
	}
	unit := filepath.Join(work, "library.cpp")
	if err = koichirogate.WriteImplementation(unit, implementation.CPP); err != nil {
		return err
	}
	if err = writeCMakePackage(work, o, implementation.NativeThreads, targets, headers, tools.CShared); err != nil {
		return err
	}
	original, err := bundle.Digest(unit)
	if err != nil {
		return err
	}
	build := filepath.Join(work, "build")
	if err = cmakePhase(ctx, tools.CMake, log, append([]string{"-S", work, "-B", build}, config...)...); err != nil {
		return err
	}
	if err = unchanged(unit, original); err != nil {
		return err
	}
	database := filepath.Join(build, "compile_commands.json")
	digest, err := packageCompileCommand(database, unit)
	if err != nil {
		return err
	}
	flags := []string{"-std=c++20", fmt.Sprintf("-O%d", o.Optimize)}
	if o.Source.DebugLocations {
		flags = append(flags, "-g", "-gdwarf-4")
	}
	if err = verifyImplementation(ctx, implementation, o.Koichiro, unit, work, database, flags, log); err != nil {
		return err
	}
	for _, item := range []struct{ path, digest string }{{unit, original}, {database, digest}} {
		if err = unchanged(item.path, item.digest); err != nil {
			return err
		}
	}
	buildArgs := []string{"--build", build}
	if o.Jobs > 0 {
		buildArgs = append(buildArgs, "--parallel", strconv.Itoa(o.Jobs))
	}
	if err = cmakePhase(ctx, tools.CMake, log, buildArgs...); err != nil {
		return err
	}
	if err = unchanged(unit, original); err != nil {
		return err
	}
	if err = unchanged(database, digest); err != nil {
		return err
	}
	prefix := filepath.Join(work, "prefix")
	if err = cmakePhase(ctx, tools.CMake, log, "--install", build, "--prefix", prefix); err != nil {
		return err
	}
	if err = validatePackagePrefix(prefix, o.Source.Library, headers, tools.CShared); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = requireNewPrefix(o.Output); err != nil {
		return err
	}
	if err = os.Rename(prefix, o.Output); err != nil {
		return err
	}
	_, err = fmt.Fprintln(log, "Installed CMake package", o.Source.Library, "in", o.Output)
	return err
}

func validatePackagePrefix(prefix, name string, headers sourcecompiler.LibraryHeaders, shared bool) error {
	cmake := filepath.Join("lib", "cmake", name)
	library := "lib" + name + ".a"
	if shared {
		library = "lib" + name + ".so"
	}
	for _, artifact := range []string{filepath.Join("lib", library), filepath.Join(cmake, name+"Config.cmake"), filepath.Join(cmake, name+"Targets.cmake")} {
		info, err := os.Lstat(filepath.Join(prefix, artifact))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("CMake package artifact missing or invalid: %s", artifact)
		}
	}
	for ext, want := range packageHeaders(headers, shared) {
		path := filepath.Join(prefix, "include", name+ext)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(want)) {
			return fmt.Errorf("missing or invalid package header %s", name+ext)
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			return fmt.Errorf("installed header differs from generated interface: %s", name+ext)
		}
	}
	if shared {
		return checkSharedExports(filepath.Join(prefix, "lib", library), headers.CSymbols)
	}
	return nil
}

func requireNewPrefix(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("package output already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func cmakePhase(ctx context.Context, tool string, log io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("CMake %s: %w", args[0], ctx.Err())
		}
		return fmt.Errorf("CMake %s: %w", args[0], err)
	}
	return nil
}

func packageCompileCommand(path, source string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read CMake compile commands: %w", err)
	}
	var entries []struct{ File, Directory, Command string }
	if err = json.Unmarshal(data, &entries); err != nil {
		return "", fmt.Errorf("read CMake compile commands: %w", err)
	}
	if len(entries) != 1 || !filepath.IsAbs(entries[0].Directory) || strings.TrimSpace(entries[0].Command) == "" {
		return "", fmt.Errorf("expected one CMake compile command for the generated library")
	}
	entry := entries[0].File
	if !filepath.IsAbs(entry) {
		entry = filepath.Join(entries[0].Directory, entry)
	}
	if filepath.Clean(entry) != source {
		return "", fmt.Errorf("CMake compile command does not describe the generated library")
	}
	return bundle.Digest(path)
}
