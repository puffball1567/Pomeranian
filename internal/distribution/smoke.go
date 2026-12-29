package distribution

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"regexp"
)

type checkerScope struct {
	Functions int      `json:"functions"`
	Modeled   int      `json:"modeled"`
	Verified  int      `json:"verified"`
	Axes      []string `json:"axes"`
}
type execution struct {
	Mode   string   `json:"mode"`
	Stdout string   `json:"stdout"`
	Exit   int      `json:"exit"`
	Memory []string `json:"memory,omitempty"`
}
type example struct {
	Name       string       `json:"name"`
	Source     string       `json:"source"`
	CPP        string       `json:"cppSHA256"`
	CPPStdout  string       `json:"cppStdout"`
	Koichiro   checkerScope `json:"koichiro"`
	Executions []execution  `json:"executions"`
}
type smokeReport struct {
	Schema        int               `json:"schemaVersion"`
	BuildManifest string            `json:"buildManifestSHA256"`
	Version       string            `json:"version"`
	Profile       string            `json:"profile"`
	Artifacts     map[string]string `json:"bundleArtifacts"`
	Tools         map[string]string `json:"toolSHA256"`
	SourceFiles   map[string]string `json:"sourceFiles"`
	NativeHeader  checkerScope      `json:"nativeHeader"`
	Reference     checkerScope      `json:"referenceKoichiro"`
	Examples      []example         `json:"examples"`
	Diagnostics   map[string]string `json:"diagnostics"`
}

var heapUsage = regexp.MustCompile(`^total heap usage: ([0-9,]+) allocs, ([0-9,]+) frees, [0-9,]+ bytes allocated$`)

func validScope(s checkerScope) bool {
	if s.Functions <= 0 || s.Modeled < 0 || s.Verified != s.Modeled || len(s.Axes) != 3 {
		return false
	}
	names := map[string]bool{}
	for _, name := range s.Axes {
		if names[name] {
			return false
		}
		names[name] = true
	}
	return names["ownership"] && names["bounds"] && names["initialisation"]
}
func validateSmoke(data []byte, m bundle.Manifest, root, manifestHash string) error {
	var report smokeReport
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&report); err != nil {
		return fmt.Errorf("smoke report: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("smoke report must contain one JSON document")
	}
	if report.Schema != 3 || report.BuildManifest != manifestHash || report.Version != m.Version || report.Profile != "linux/amd64-clang-libstdc++" || m.Host != "linux/amd64" {
		return fmt.Errorf("unsupported/mismatched smoke profile or version")
	}
	if !bundle.SameDigests(report.Artifacts, m.Artifacts) || !bundle.SameDigests(report.Tools, m.Tools) {
		return fmt.Errorf("smoke report belongs to different artifacts/tools")
	}
	expectedSources, err := bundle.SmokeSourceDigests(root)
	if err != nil {
		return err
	}
	if !bundle.SameDigests(report.SourceFiles, expectedSources) {
		return fmt.Errorf("smoke report source/script inputs changed")
	}
	if !validScope(report.NativeHeader) || report.NativeHeader.Modeled == 0 {
		return fmt.Errorf("incomplete native-header checker scope")
	}
	if !validScope(report.Reference) {
		return fmt.Errorf("incomplete C++ reference checker scope")
	}
	expected := map[string]string{"quickstart": "examples/quickstart/main.kirsrc", "modules": "examples/quickstart/modules.kirsrc", "native-strings": "examples/native-string-arrays/main.kirsrc"}
	modes := map[string]bool{"O0": true, "O2": true, "asan-O0": true, "asan-O2": true, "valgrind-O0": true, "valgrind-O2": true}
	seen := map[string]bool{}
	for _, e := range report.Examples {
		if expected[e.Name] == "" || expected[e.Name] != e.Source || seen[e.Name] || !bundle.ValidDigest(e.CPP) || e.CPPStdout != "42\n" {
			return fmt.Errorf("incomplete/duplicate smoke example")
		}
		if !validScope(e.Koichiro) {
			return fmt.Errorf("smoke example %q: incomplete Koichiro scope (%d/%d modeled memory functions verified, axes %v)", e.Name, e.Koichiro.Verified, e.Koichiro.Modeled, e.Koichiro.Axes)
		}
		seen[e.Name] = true
		if e.Name == "native-strings" && e.Koichiro.Modeled == 0 {
			return fmt.Errorf("native-owner smoke profile has no modeled ownership checks")
		}
		ran := map[string]bool{}
		for _, run := range e.Executions {
			if !modes[run.Mode] || ran[run.Mode] || run.Exit != 0 || run.Stdout != e.CPPStdout {
				return fmt.Errorf("failed, missing or duplicate native execution")
			}
			ran[run.Mode] = true
			if run.Mode == "valgrind-O0" || run.Mode == "valgrind-O2" {
				if len(run.Memory) != 3 || run.Memory[0] != "in use at exit: 0 bytes in 0 blocks" || run.Memory[2] != "ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)" {
					return fmt.Errorf("incomplete Valgrind exit evidence")
				}
				match := heapUsage.FindStringSubmatch(run.Memory[1])
				if len(match) != 3 || match[1] != match[2] {
					return fmt.Errorf("invalid Valgrind allocation summary")
				}
			} else if len(run.Memory) != 0 {
				return fmt.Errorf("unexpected native execution metadata")
			}
		}
		if len(ran) != len(modes) {
			return fmt.Errorf("incomplete native execution matrix")
		}
	}
	if len(seen) != len(expected) || len(report.Diagnostics) != 2 || report.Diagnostics["invalidSource"] != "rejected-no-artifact" || report.Diagnostics["missingFrontend"] != "rejected-no-artifact" {
		return fmt.Errorf("incomplete smoke/diagnostic evidence")
	}
	return nil
}
