// Package buildinfo identifies the compiler distribution, independently of KIR.
package buildinfo

import (
	"runtime/debug"
	"strings"
)

// CompilerCommand is the canonical CLI name; the language remains Pomeranian.
const CompilerCommand = "pomec"

const ModulePath = "github.com/puffball1567/pomeranian"
const developmentVersion = "0.0.0-dev"

// Version stays a development version until a release is explicitly prepared.
// Release builds can set it with -ldflags=-X=github.com/puffball1567/pomeranian/internal/buildinfo.Version=… .
var Version = developmentVersion

// IsRelease identifies builds stamped with a compiler release version.
func IsRelease() bool { return Version != developmentVersion }

// ModuleVersion is set by versioned Go installs and runs. A bundle's linker
// stamp takes precedence over Go module metadata.
func ModuleVersion() string {
	if Version == developmentVersion {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path == ModulePath && strings.HasPrefix(info.Main.Version, "v") {
			return info.Main.Version
		}
	}
	return ""
}

// DisplayVersion includes the Go module version when no bundle stamp exists.
func DisplayVersion() string {
	if v := ModuleVersion(); v != "" {
		return strings.TrimPrefix(v, "v")
	}
	return Version
}
