package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"path/filepath"
	"strings"
)

func verifyCPPDistinctControls(source string, functions []Function, runControl func(string, string, func([]byte, string) error) error) error {
	targets, err := cppDistinctTargets(source, functions)
	if err != nil {
		return err
	}
	for i, target := range targets {
		contract := target.contract
		subject := fmt.Sprintf("'%s' declares '%s' and '%s' `@distinct`", contract.Helper, contract.First, contract.Second)
		aliased := source[:target.argumentStart] + target.firstObject + source[target.argEnd:]
		line := strings.Count(source[:target.callStart], "\n") + 1
		if err := runControl(fmt.Sprintf("distinct-%d-aliased.cpp", i), aliased, distinctRejection("DISTINCT_ALIASED", line, subject)); err != nil {
			return err
		}
		prefix := source + fmt.Sprintf("\ninline %s kir_distinct_control_%d(const %s* a, const %s* b) noexcept {\n",
			target.returnType, i, target.scalar, target.scalar)
		unproven := prefix + "  return " + contract.Helper + "(a, b);\n}\n"
		if err := runControl(fmt.Sprintf("distinct-%d-unproven.cpp", i), unproven,
			distinctRejection("DISTINCT_UNPROVEN", strings.Count(prefix, "\n")+1, subject)); err != nil {
			return err
		}
	}
	return nil
}

func distinctRejection(code string, line int, subject string) func([]byte, string) error {
	return func(data []byte, path string) error {
		var report koichirogate.Report
		if err := json.Unmarshal(data, &report); err != nil {
			return fmt.Errorf("invalid Koichiro distinct control report: %w", err)
		}
		if report.Version == 1 && report.Tool == "koichiro" {
			for _, finding := range report.Findings {
				if finding.Code == code && finding.Severity == "error" && filepath.Clean(finding.File) == path &&
					finding.Line == line && strings.Contains(finding.Message, subject) {
					return nil
				}
			}
		}
		return fmt.Errorf("Koichiro distinct control %s lacks %s on line %d", filepath.Base(path), code, line)
	}
}
