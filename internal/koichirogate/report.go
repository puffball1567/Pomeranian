// Package koichirogate enforces the mandatory compiler pre-compilation checks.
package koichirogate

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"path/filepath"
	"strings"
)

// ImplementationOptIns enables the three mandatory axes on generated C++.
// These comments configure analysis; callers must still run the checker.
const ImplementationOptIns = "// @koichiro file\n// @spatial file\n// @initcheck file\n"

type Axis struct {
	Mode      string   `json:"mode"`
	Checked   int      `json:"checked"`
	Unchecked []string `json:"unchecked"`
}
type FileScope struct {
	File      string          `json:"file"`
	Functions int             `json:"functions"`
	Axes      map[string]Axis `json:"axes"`
}
type Finding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// FindingsError preserves checker findings in translation-unit coordinates.
type FindingsError struct {
	Cause    error
	Findings []Finding
	Vouches  []any
}

func (e *FindingsError) Error() string {
	return fmt.Sprintf("koichiro findings/unchecked overrides: %v; findings=%+v %s",
		e.Cause, e.Findings, unsafeVouchSummary(e.Vouches))
}

type Coverage struct {
	MemoryFunctions  int                     `json:"memoryFunctions"`
	Verified         int                     `json:"verified"`
	Red              *int                    `json:"red"`
	UnsafeVouches    []any                   `json:"unsafeVouches"`
	Flows            []Flow                  `json:"flows"`
	ContractPackages []contractPackageReport `json:"contractPackages"`
}

// Koichiro 0.4.3 identifies the suppressed finding. Older and malformed
// entries still count as overrides and must never be accepted silently.
func unsafeVouchSummary(entries []any) string {
	var out strings.Builder
	fmt.Fprintf(&out, "unsafeVouches=%d", len(entries))
	for _, entry := range entries {
		fields, _ := entry.(map[string]any)
		code, _ := fields["code"].(string)
		if code == "" {
			continue
		}
		fn, _ := fields["function"].(string)
		line, _ := fields["line"].(float64)
		fmt.Fprintf(&out, " [code=%q function=%q line=%g]", code, fn, line)
	}
	return out.String()
}

type Flow struct {
	Entry    string `json:"entry"`
	Verified bool   `json:"verified"`
	Blockers []any  `json:"blockers"`
}
type Report struct {
	Version  int         `json:"version"`
	Tool     string      `json:"tool"`
	Findings []Finding   `json:"findings"`
	Scope    []FileScope `json:"scope"`
	Coverage Coverage    `json:"coverage"`
}

func requireVerifiedFlows(coverage Coverage, directive string, names ...string) error {
	for _, name := range names {
		seen := false
		for _, flow := range coverage.Flows {
			if flow.Entry != name {
				continue
			}
			if !flow.Verified || flow.Blockers == nil || len(flow.Blockers) != 0 {
				return fmt.Errorf("Koichiro reports an unverified %s flow for %s", directive, name)
			}
			seen = true
		}
		if !seen {
			return fmt.Errorf("Koichiro omitted a verified %s flow for %s", directive, name)
		}
	}
	return nil
}

// ValidateScope requires affirmative file-wide coverage for each input. Empty
// bodies still require the opt-in markers; missing metadata is not a pass.
func ValidateScope(files []string, scopes []FileScope) (string, error) {
	return validateScope(files, scopes, 0)
}

func validateScope(files []string, scopes []FileScope, checks koichirochecks.Set) (string, error) {
	if len(files) == 0 || scopes == nil {
		return "", fmt.Errorf("koichiro scope metadata and implementation files are required")
	}
	expected := map[string]bool{}
	for _, file := range files {
		path, err := filepath.Abs(file)
		if err != nil {
			return "", err
		}
		if expected[path] {
			return "", fmt.Errorf("duplicate koichiro input")
		}
		expected[path] = true
	}
	seen := map[string]bool{}
	axes := append([]string{"ownership"}, (checks | koichirochecks.Mandatory).Names()...)
	names := 0
	for _, scope := range scopes {
		file, err := filepath.Abs(scope.File)
		if err != nil {
			return "", err
		}
		if !expected[file] || seen[file] || scope.Functions < 0 {
			return "", fmt.Errorf("koichiro scope is incomplete or malformed for %s", scope.File)
		}
		for _, name := range axes {
			axis, present := scope.Axes[name]
			if !present || axis.Mode != "file" || axis.Checked != scope.Functions || len(axis.Unchecked) != 0 {
				return "", fmt.Errorf("koichiro %s scope is incomplete or malformed for %s", name, scope.File)
			}
		}
		seen[file] = true
		names += scope.Functions
	}
	if len(seen) != len(expected) {
		return "", fmt.Errorf("koichiro scope reports %d of %d implementation files", len(seen), len(expected))
	}
	return fmt.Sprintf("%s scope=file for %d units/%d reported function-name entries", strings.Join(axes, ","), len(seen), names), nil
}
