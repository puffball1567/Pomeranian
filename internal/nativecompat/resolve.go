package nativecompat

import (
	"fmt"
	"strings"

	"github.com/puffball1567/pomeranian/internal/bundle"
)

// ValidLock checks the shape of the recorded inputs. The package manager also
// reconstructs the declaration from the pinned snapshot before using it.
func (d *Declaration) ValidLock() bool {
	if d == nil {
		return true
	}
	hasManifest := d.Build != nil || len(d.Targets) > 0
	if hasManifest && !bundle.ValidDigest(d.SHA256) || !hasManifest && d.SHA256 != "" {
		return false
	}
	for name, input := range d.Inputs {
		if !IsBuildFile(name) || !bundle.ValidDigest(input.SHA256) {
			return false
		}
	}
	if d.Database != nil {
		return bundle.ValidDigest(d.Database.SHA256)
	}
	return hasManifest || len(d.Inputs) > 0
}

func (d *Declaration) checkBuild() error {
	if d == nil || d.Build == nil {
		return nil
	}
	b := d.Build
	if b.Compiler != "" {
		for name, p := range d.Targets {
			if p.Compiler != "" && p.Compiler != b.Compiler {
				return fmt.Errorf("%s: build.compiler %s conflicts with targets.%s.compiler %s", Filename, b.Compiler, name, p.Compiler)
			}
		}
	}
	if d.Database == nil {
		return nil
	}
	for _, cmd := range d.Database.Commands {
		if b.Compiler != "" && cmd.Compiler != "unknown" && b.Compiler != cmd.Compiler && !(b.Compiler == "apple-clang" && cmd.Compiler == "clang") {
			return fmt.Errorf("%s: build.compiler %s conflicts with %s compiler %s", Filename, b.Compiler, DatabaseName, cmd.Compiler)
		}
		if b.CompilerVersion != "" && cmd.CompilerVersion != "" &&
			!strings.HasPrefix(b.CompilerVersion+".", cmd.CompilerVersion+".") && !strings.HasPrefix(cmd.CompilerVersion+".", b.CompilerVersion+".") {
			return fmt.Errorf("%s: compiler version %s conflicts with %s version %s", Filename, b.CompilerVersion, DatabaseName, cmd.CompilerVersion)
		}
		if b.Standard != "" && cmd.Standard != "" && b.Standard != cmd.Standard && strings.Contains(b.Standard, "++") == strings.Contains(cmd.Standard, "++") {
			return fmt.Errorf("%s: build.standard %s conflicts with %s standard %s", Filename, b.Standard, DatabaseName, cmd.Standard)
		}
	}
	return nil
}

// Compiler selects an origin for a single-toolchain build. Unknown drivers
// require an explicit declaration. The default is only for absent evidence.
func (d *Declaration) Compiler(target string) (string, error) {
	r, err := d.Select(target, Settings{})
	if err != nil {
		return "", err
	}
	if len(r.Missing) > 0 {
		return "", fmt.Errorf("unresolved %s; specify build.compiler or build.standard in %s", strings.Join(r.Missing, ", "), Filename)
	}
	return r.Compiler, nil
}

// Ignore known foreign triples in multi-target databases. Keep observations
// without a recognizable target so an explicit driver cannot silently vanish.
func (c Command) otherTarget(target string) bool {
	os, arch, ok := strings.Cut(target, "-")
	if !ok || c.Target == "" {
		return false
	}
	parts := strings.Split(strings.ToLower(c.Target), "-")
	switch parts[0] {
	case "x86_64", "amd64":
		if arch != "x86_64" {
			return true
		}
	case "aarch64", "arm64":
		if arch != "arm64" {
			return true
		}
	}
	for _, part := range parts[1:] {
		switch part {
		case "linux":
			return os != "linux"
		case "windows", "mingw32":
			return os != "windows"
		case "darwin", "macos", "macosx":
			return os != "macos"
		}
	}
	return false
}

// Never substitute a different backend when the recorded build needs GCC.
func (d *Declaration) CheckHosted(target string) error {
	name, err := d.Compiler(target)
	if err != nil {
		return err
	}
	if name != "clang" {
		return fmt.Errorf("%s requires %s compatibility; this native build supports clang only", target, name)
	}
	return nil
}
