package koichirogate

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const terminalControl = ImplementationOptIns + `#include <cstdlib>
` + koichirochecks.TerminalPrimitive + `
void gateTerminal(bool stop) {
  // @mem terminal_path { free: free, owner: p }
  char* p = (char*)malloc(8);
  if (!p) return;
  if (stop) {
    goto kir_terminal_control;
    // @goto_noreturn
    kir_terminal_control:
    ` + koichirochecks.TerminalCall + `
  }
  free(p);
}
`

// Koichiro treats a marked target as terminal. Confirm that the actual emitted
// labels call the compiler trap so the marker cannot hide a returning path.
func validateTerminalShapes(code string, count int) error {
	if strings.Count(code, koichirochecks.TerminalPrimitive+"\n") != 1 ||
		strings.Count(code, koichirochecks.TerminalMacroGuard) != 2 {
		return fmt.Errorf("generated C++ is missing the compiler terminal primitive or its macro guards")
	}
	lines := strings.Split(code, "\n")
	labels := make(map[string]bool, count)
	for index, line := range lines {
		label, ok := strings.CutSuffix(strings.TrimSpace(line), ":")
		if !ok || !strings.HasPrefix(label, koichirochecks.TerminalLabelPrefix) {
			continue
		}
		if labels[label] || index < 2 || index+1 >= len(lines) ||
			strings.TrimSpace(lines[index-2]) != "goto "+label+";" ||
			strings.TrimSpace(lines[index-1]) != "// @goto_noreturn" ||
			strings.TrimSpace(lines[index+1]) != koichirochecks.TerminalCall {
			return fmt.Errorf("generated C++ contains an invalid terminal path for %s", label)
		}
		labels[label] = true
	}
	if len(labels) != count {
		return fmt.Errorf("generated C++ contains %d of %d marked terminal paths", len(labels), count)
	}
	return nil
}

func verifyTerminalPaths(ctx context.Context, o Options) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("@goto_noreturn requires one generated C++ implementation")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	if err := validateTerminalShapes(string(data), o.TerminalPaths); err != nil {
		return err
	}
	// Analyze both controls without compiling or running either one.
	axes := o.Checks &^ koichirochecks.Mandatory
	marked := filepath.Join(o.WorkDir, "koichiro-marked-terminal.cpp")
	if err := os.WriteFile(marked, axes.Annotate([]byte(terminalControl)), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{marked})
	if err != nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 || *report.Coverage.Red != 0 {
		return fmt.Errorf("Koichiro did not verify the marked terminal control: %v", err)
	}
	if _, err := validateScope([]string{marked}, report.Scope, o.Checks); err != nil {
		return err
	}
	if err := requireVerifiedFlows(report.Coverage, "@goto_noreturn", "gateTerminal"); err != nil {
		return err
	}

	control := strings.Replace(terminalControl, "// @goto_noreturn", "", 1)
	unmarked := filepath.Join(o.WorkDir, "koichiro-unmarked-terminal.cpp")
	if err := os.WriteFile(unmarked, axes.Annotate([]byte(control)), 0600); err != nil {
		return err
	}
	report, err = check(ctx, o, []string{unmarked})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the unmarked terminal control: %v", err)
	}
	if _, err := validateScope([]string{unmarked}, report.Scope, o.Checks); err != nil {
		return err
	}
	before, _, _ := strings.Cut(control, "    goto kir_terminal_control;")
	line := strings.Count(before, "\n") + 1
	for _, f := range report.Findings {
		if f.File == unmarked && f.Line == line && f.Code == "UNSTRUCTURED_GOTO" && f.Severity == "error" {
			return nil
		}
	}
	return fmt.Errorf("Koichiro omitted the unmarked terminal jump finding at line %d", line)
}
