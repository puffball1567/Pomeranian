package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"path/filepath"
	"strings"
)

func verifyCPPLockControls(source string, functions []Function, checkShared func(string) error, runControl func(string, string, func([]byte, string) error) error) error {
	targets, err := cppLockTargets(source, functions)
	if err != nil {
		return err
	}
	// Only the checker sees these copies. Never change the storage duration
	// of the adapter frozen in the import evidence or emitted to C++.
	var shared []cppTextEdit
	for _, target := range targets {
		if target.contract.Guarded != nil {
			shared = append(shared, target.shared)
		}
	}
	if len(shared) != 0 {
		if err := checkShared(applyCPPTextEdits(source, shared)); err != nil {
			return err
		}
	}
	for i, target := range targets {
		if order := target.contract.Order; order != nil {
			edit := target.reverse
			line := strings.Count(source[:max(edit[0].start, edit[1].start)], "\n") + 1
			code := applyCPPTextEdits(source, edit)
			match := func(f koichirogate.Finding) bool {
				return f.Line == line && strings.Contains(f.Message, "@lock_order("+order.First+" < "+order.Second+")")
			}
			if err := runControl(fmt.Sprintf("locks-%d-reversed.cpp", i), code, cppLockRejection("LOCK_ORDER_VIOLATION", match)); err != nil {
				return err
			}
		}
		if guarded := target.contract.Guarded; guarded != nil {
			code := applyCPPTextEdits(source, append(target.guard, shared...))
			match := func(f koichirogate.Finding) bool {
				return target.accesses[f.Line] && strings.Contains(f.Message, "'"+target.instance+"->"+guarded.Field+"'") &&
					strings.Contains(f.Message, "@guarded_by("+target.instance+"->"+guarded.Mutex+")")
			}
			if err := runControl(fmt.Sprintf("locks-%d-unguarded.cpp", i), code, cppLockRejection("UNGUARDED_ACCESS", match)); err != nil {
				return err
			}
		}
	}
	handoffs, err := cppHandoffTargets(source, functions)
	if err != nil {
		return err
	}
	for i, target := range handoffs {
		for _, control := range target.controls {
			match := func(f koichirogate.Finding) bool {
				return f.Line >= control.firstLine && f.Line <= control.lastLine && strings.Contains(f.Message, control.operand)
			}
			code := applyCPPTextEdits(source, control.edits)
			if err := runControl(fmt.Sprintf("handoff-%d-%s.cpp", i, control.name), code, cppLockRejection(control.code, match)); err != nil {
				return err
			}
		}
	}
	return nil
}

func cppLockRejection(code string, matches func(koichirogate.Finding) bool) func([]byte, string) error {
	return func(data []byte, path string) error {
		var report koichirogate.Report
		if err := json.Unmarshal(data, &report); err != nil {
			return fmt.Errorf("invalid Koichiro lock control report: %w", err)
		}
		if report.Version == 1 && report.Tool == "koichiro" {
			for _, finding := range report.Findings {
				if finding.Code == code && finding.Severity == "error" &&
					filepath.Clean(finding.File) == path && matches(finding) {
					return nil
				}
			}
		}
		return fmt.Errorf("Koichiro lock control %s lacks %s at the expected native operation", filepath.Base(path), code)
	}
}
