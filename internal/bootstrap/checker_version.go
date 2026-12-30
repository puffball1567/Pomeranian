package bootstrap

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/puffball1567/pomeranian/internal/buildinfo"
)

// Older installers pass the checker pinned by their own launcher. Check the
// target release's requirement before running the native frontend gate.
func verifyReleaseChecker(ctx context.Context, checker, version string) error {
	output, err := exec.CommandContext(ctx, checker, "--version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("probe Koichiro %s: %w: %s", checker, err, strings.TrimSpace(string(output)))
	}
	fields := strings.Fields(string(output))
	expected := buildinfo.DefaultKoichiroRelease().Version
	if len(fields) >= 2 && fields[0] == "koichiro" && fields[1] == expected {
		return nil
	}
	return fmt.Errorf("Pomeranian v%s requires Koichiro %s, got %q. Use go run %s/tools/pomec@v%s self install --version v%s",
		version, expected, strings.TrimSpace(string(output)), buildinfo.ModulePath, version, version)
}
