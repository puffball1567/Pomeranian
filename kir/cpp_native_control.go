package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"path/filepath"
	"strings"
)

func cppNativeControlRejection(kind, code string, line int, detail string) func([]byte, string) error {
	return func(data []byte, path string) error {
		var report koichirogate.Report
		if err := json.Unmarshal(data, &report); err != nil {
			return fmt.Errorf("invalid Koichiro %s control report: %w", kind, err)
		}
		if report.Version == 1 && report.Tool == "koichiro" {
			for _, finding := range report.Findings {
				if finding.Code == code && finding.Severity == "error" && filepath.Clean(finding.File) == path &&
					finding.Line == line && strings.Contains(finding.Message, detail) {
					return nil
				}
			}
		}
		return fmt.Errorf("Koichiro %s control %s lacks %s on line %d", kind, filepath.Base(path), code, line)
	}
}
