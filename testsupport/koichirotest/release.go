// Package koichirotest selects the project's installed checker for native tests.
package koichirotest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/puffball1567/pomeranian/internal/buildinfo"
)

var Version = buildinfo.DefaultKoichiroRelease().Version

// Configure uses the same versioned executable as the development bundle.
// An explicitly empty setting must still exercise the missing-checker path.
func Configure(root string) error {
	if _, explicit := os.LookupEnv("KIR_KOICHIRO"); explicit {
		return nil
	}
	path, err := filepath.Abs(filepath.Join(root, "build", "koichiro-v"+Version, "koichiro"))
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Pure KIR tests can run without a native toolchain. The native gates
		// retain their own missing-checker diagnostics.
		return nil
	} else if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return fmt.Errorf("probe %s: %w", path, err)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 2 || fields[0] != "koichiro" || fields[1] != Version {
		return fmt.Errorf("expected koichiro %s at %s, got %q", Version, path, strings.TrimSpace(string(out)))
	}
	return os.Setenv("KIR_KOICHIRO", path)
}
