package kir

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
)

func verifyCPPRefcountControls(source string, contracts []CPPRefcountContract,
	runControl func(string, string, func([]byte, string) error) error) error {
	for i, c := range contracts {
		// An independently borrowed parameter starts with no share of its own.
		// A retain with no release must be rejected against this exact contract.
		prefix := source + fmt.Sprintf("\ninline void kir_refcount_control_%d(%s* kir_counted) noexcept {\n", i, c.Type)
		control := prefix + "  " + c.Retain + "(kir_counted);\n}\n"
		line := strings.Count(prefix, "\n") + 1
		if err := runControl(fmt.Sprintf("refcount-%d.cpp", i), control, refcountLeakFinding(line, c.Release)); err != nil {
			return err
		}
	}
	return nil
}

func refcountLeakFinding(line int, release string) func([]byte, string) error {
	return func(data []byte, path string) error {
		var report koichirogate.Report
		if err := json.Unmarshal(data, &report); err != nil {
			return fmt.Errorf("invalid Koichiro reference-count control: %w", err)
		}
		if report.Version == 1 && report.Tool == "koichiro" {
			for _, finding := range report.Findings {
				if finding.Code == "COUNT_LEAK" && finding.Severity == "error" &&
					filepath.Clean(finding.File) == path && finding.Line == line &&
					strings.Contains(finding.Message, "a share of 'kir_counted'") &&
					strings.Contains(finding.Message, "release it with '"+release+"'") {
					return nil
				}
			}
		}
		return fmt.Errorf("Koichiro reference-count control lacks COUNT_LEAK for %s on line %d", release, line)
	}
}
