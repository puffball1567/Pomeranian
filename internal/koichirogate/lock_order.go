package koichirogate

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"path/filepath"
	"strings"
)

func lockFindings(files []string, orders []koichirochecks.LockOrder, requirements []koichirochecks.LockRequirement, findings []Finding) ([]Finding, error) {
	if len(orders) == 0 && len(requirements) == 0 {
		return findings, nil
	}
	if len(files) != 1 {
		return nil, fmt.Errorf("Koichiro lock contracts require one generated translation unit")
	}
	source, err := os.ReadFile(files[0])
	if err != nil {
		return nil, err
	}
	return ValidateLockFindings(files[0], string(source), orders, requirements, findings)
}

func ValidateLockFindings(path, source string, orders []koichirochecks.LockOrder, requirements []koichirochecks.LockRequirement, findings []Finding) ([]Finding, error) {
	remaining, err := ValidateLockOrderFindings(path, source, orders, findings)
	if err != nil {
		return nil, err
	}
	return validateLockRequirementFindings(path, source, requirements, remaining)
}

// ValidateLockOrderFindings consumes only the exact advisories corresponding
// to the expected orders at their generated locations.
func ValidateLockOrderFindings(path, source string, orders []koichirochecks.LockOrder, findings []Finding) ([]Finding, error) {
	if len(orders) == 0 {
		return findings, nil
	}
	declarations := make(map[string]koichirochecks.LockOrder, len(orders))
	for _, order := range orders {
		declarations[order.Directive()] = order
	}
	expected := make(map[int]string, len(orders))
	for i, line := range strings.Split(source, "\n") {
		directive := strings.TrimSpace(line)
		order, ok := declarations[directive]
		if ok {
			expected[i+1] = "advisory: acquire '" + order.First + "' before '" + order.Second +
				"'. Reviewer: verify no path acquires them in the reverse order (deadlock risk)."
			delete(declarations, directive)
		}
	}
	if len(expected) != len(orders) {
		return nil, fmt.Errorf("generated C++ contains %d of %d expected @lock_order locations", len(expected), len(orders))
	}
	return validateLockAdvisories(path, "LOCK_ORDER", expected, findings)
}

func validateLockAdvisories(path, code string, expected map[int]string, findings []Finding) ([]Finding, error) {
	var remaining []Finding
	for _, finding := range findings {
		if finding.Code != code {
			remaining = append(remaining, finding)
			continue
		}
		message, ok := expected[finding.Line]
		if !ok || filepath.Clean(finding.File) != filepath.Clean(path) ||
			finding.Severity != "advisory" || finding.Message != message {
			return nil, fmt.Errorf("unexpected Koichiro %s finding at line %d", code, finding.Line)
		}
		delete(expected, finding.Line)
	}
	if len(expected) != 0 {
		return nil, fmt.Errorf("Koichiro omitted %d %s advisories", len(expected), code)
	}
	return remaining, nil
}
