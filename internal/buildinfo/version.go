// Package buildinfo identifies the compiler distribution, independently of KIR.
package buildinfo

// CompilerCommand is the canonical CLI name; the language remains Pomeranian.
const CompilerCommand = "pomec"

// Version stays a development version until a release is explicitly prepared.
// Release builds can set it with -ldflags=-X=go-to-nim/internal/buildinfo.Version=… .
var Version = "0.2.0-dev"
