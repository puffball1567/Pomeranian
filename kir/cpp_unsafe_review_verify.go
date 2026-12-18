package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"os"
	"path/filepath"
	"strings"
)

func verifyCPPUnsafeReview(source, dir string, functions []Function, run func(string, string, int) ([]byte, error),
	runControl func(string, string, func([]byte, string) error) error) error {
	sites, err := cppUnsafeReleaseSites(source, functions)
	if err != nil {
		return err
	}
	line := func(offset int) int { return strings.Count(source[:offset], "\n") + 1 }
	expected := make(map[int]bool, len(sites))
	for i, site := range sites {
		if expected[line(site.end)] {
			return fmt.Errorf("@unsafe review requires a separate line for each release")
		}
		expected[line(site.end)] = true
		duplicate := source[:site.end] + " " + strings.TrimSpace(source[site.start:site.end]) + source[site.end:]
		validate := cppNativeControlRejection("unsafe review", "DOUBLE_FREE", line(site.end), "double free of '"+site.owner+"'")
		if err := runControl(fmt.Sprintf("unsafe-%d-double-free.cpp", i), duplicate, validate); err != nil {
			return err
		}
	}

	// Koichiro returns a failure status for STALE_UNSAFE warnings. The marked
	// audit requires exactly those warnings and a zero-vouch report.
	marked := annotateUnsafeReview(source, sites)
	path := filepath.Join(dir, "unsafe-review.cpp")
	if err := os.WriteFile(path, []byte(marked), 0600); err != nil {
		return err
	}
	data, err := run("--format=json", path, 1)
	if err != nil {
		return err
	}
	return validateUnsafeReviewReport(data, path, marked, functions, expected)
}

func validateUnsafeReviewReport(data []byte, path, marked string, functions []Function, expected map[int]bool) error {
	var report koichirogate.Report
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro unsafe-review report: %w", err)
	}
	coverage := report.Coverage
	if report.Version != 1 || report.Tool != "koichiro" || report.Findings == nil ||
		coverage.Red == nil || *coverage.Red != 0 || coverage.UnsafeVouches == nil || len(coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro unsafe review requires zero findings suppressed by a vouch and zero Red functions")
	}
	findings, err := koichirogate.ValidateLockFindings(path, marked, cppLockOrders(functions), cppLockRequirements(functions), report.Findings)
	if err != nil {
		return err
	}
	for _, finding := range findings {
		if !expected[finding.Line] || filepath.Clean(finding.File) != path || finding.Code != "STALE_UNSAFE" ||
			finding.Severity != "warning" || finding.Message != "`@unsafe` here suppresses nothing" {
			return fmt.Errorf("unexpected Koichiro unsafe-review finding %s on line %d", finding.Code, finding.Line)
		}
		delete(expected, finding.Line)
	}
	if len(expected) != 0 {
		return fmt.Errorf("Koichiro omitted %d @unsafe review confirmations", len(expected))
	}
	return nil
}
