package sourcepackagecli

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type vcpkgOptions struct {
	project, manifest, root, triplet string
	projectSpecified, dryRun         bool
}

var vcpkgPortName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func manageVcpkg(ctx context.Context, action string, arguments []string, sourceSpecified bool, options vcpkgOptions, output, diagnostics io.Writer) error {
	ports := make([]string, 0, len(arguments))
	for _, argument := range arguments {
		port, qualified := strings.CutPrefix(argument, "vcpkg:")
		if (!qualified && !sourceSpecified) || !vcpkgPortName.MatchString(port) {
			return fmt.Errorf("expected a vcpkg port name, got %q", argument)
		}
		ports = append(ports, port)
	}
	if (action == "update" || action == "upgrade") && len(ports) != 0 {
		return fmt.Errorf("to update vcpkg registry baselines, use pomec update -source vcpkg without port names")
	}
	if action == "uninstall" && len(ports) == 0 {
		return fmt.Errorf("uninstall requires at least one vcpkg port name")
	}
	manifest, err := options.manifestPath()
	if err != nil {
		return err
	}
	binary, err := options.binary()
	if err != nil {
		return err
	}
	directory := filepath.Dir(manifest)
	configuration := filepath.Join(directory, "vcpkg-configuration.json")
	mutating := !options.dryRun && (action != "install" || len(ports) > 0)
	guard, err := lockVcpkgManifest(ctx, directory)
	if err != nil {
		return err
	}
	defer guard.Close()
	current, err := readVcpkgFile(manifest)
	if err != nil {
		return err
	}
	if !current.exists && (action != "install" || len(ports) == 0) {
		return fmt.Errorf("vcpkg manifest is missing: %s", manifest)
	}
	config, err := readVcpkgFile(configuration)
	if err != nil {
		return err
	}
	run := func(args ...string) error {
		if options.triplet != "" && args[0] != "add" {
			args = append(args, "--triplet="+options.triplet)
		}
		command := exec.CommandContext(ctx, binary, args...)
		command.Dir = directory
		command.Stdout, command.Stderr = output, diagnostics
		command.WaitDelay = time.Second
		if err := command.Run(); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("vcpkg %s: %w", args[0], err)
		}
		return nil
	}
	install := func() error {
		if err := run("install", "--x-manifest-root="+directory); err != nil {
			return err
		}
		return options.saveCompatibility(ctx, directory, output)
	}
	if options.dryRun {
		return run("x-update-baseline", "--dry-run", "--x-manifest-root="+directory)
	}
	if !mutating {
		return install()
	}
	return editVcpkgFiles([]vcpkgFile{current, config}, func() error {
		switch action {
		case "install":
			if err := addVcpkgPorts(current, config, ports, run); err != nil {
				return err
			}
		case "update", "upgrade":
			if err := run("x-update-baseline", "--x-manifest-root="+directory); err != nil {
				return err
			}
		case "uninstall":
			if err := removeVcpkgPorts(current, ports); err != nil {
				return err
			}
		}
		return install()
	})
}

func (options vcpkgOptions) manifestPath() (string, error) {
	manifest := options.manifest
	if manifest == "" {
		config, err := projectconfig.Read(options.project)
		if err != nil && (options.projectSpecified || !errors.Is(err, fs.ErrNotExist)) {
			return "", fmt.Errorf("project: %w", err)
		}
		if err != nil {
			manifest = "vcpkg.json"
		} else if config.Package != nil && config.Package.VcpkgManifest != nil {
			manifest = config.FilePath(*config.Package.VcpkgManifest)
		} else {
			manifest = config.FilePath("vcpkg.json")
		}
	}
	if filepath.Base(manifest) != "vcpkg.json" {
		return "", fmt.Errorf("vcpkg manifest filename must be vcpkg.json")
	}
	return filepath.Abs(manifest)
}

func (options vcpkgOptions) binary() (string, error) {
	root := options.root
	if root == "" {
		root = os.Getenv("VCPKG_ROOT")
	}
	name := "vcpkg"
	if root != "" {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		absolute, err := filepath.Abs(root)
		if err != nil {
			return "", err
		}
		name = filepath.Join(absolute, name)
	}
	binary, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("select vcpkg with -vcpkg-root, VCPKG_ROOT or PATH: %w", err)
	}
	return filepath.Abs(binary)
}
