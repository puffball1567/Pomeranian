package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"path/filepath"
	"strings"
)

func verifyCPPJumpControls(source string, functions []Function, runControl func(string, string, func([]byte, string) error) error) error {
	plan, err := cppJumpPlanFor(source, functions)
	if err != nil {
		return err
	}
	markers := cppJumpMarker + plan.target.marker()
	start := plan.helperStart - len(markers)
	if start < 0 || source[start:plan.helperStart] != markers {
		return fmt.Errorf("expected generated Koichiro jump annotations on %s", plan.target.Helper)
	}
	for _, control := range []struct {
		name, marker, code, subject string
		line                        int
	}{
		{"undeclared", "", "UNDECLARED_LONGJMP", "'longjmp'", plan.jumpLine},
		{"unknown-target", cppJumpMarker, "UNKNOWN_LONGJMP_TARGET", "'" + plan.target.Helper + "'", plan.callLine},
	} {
		check := func(data []byte, path string) error {
			var report koichirogate.Report
			if err := json.Unmarshal(data, &report); err != nil {
				return fmt.Errorf("invalid Koichiro jump control report: %w", err)
			}
			if report.Version == 1 && report.Tool == "koichiro" {
				for _, finding := range report.Findings {
					if filepath.Clean(finding.File) == path && finding.Line == control.line &&
						finding.Code == control.code && finding.Severity == "error" && strings.Contains(finding.Message, control.subject) {
						return nil
					}
				}
			}
			return fmt.Errorf("Koichiro jump control %s lacks %s on line %d", filepath.Base(path), control.code, control.line)
		}
		if err := runControl("jump-"+control.name+".cpp", source[:start]+control.marker+source[plan.helperStart:], check); err != nil {
			return err
		}
	}
	return nil
}
