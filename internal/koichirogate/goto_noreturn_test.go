package koichirogate

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"strings"
	"testing"
)

func TestTerminalShapeRequiresCompilerTrap(t *testing.T) {
	good := koichirochecks.TerminalMacroGuard + terminalControl + koichirochecks.TerminalMacroGuard
	if err := validateTerminalShapes(good, 1); err != nil {
		t.Fatal(err)
	}
	for name, code := range map[string]string{
		"returning target":    strings.Replace(good, koichirochecks.TerminalCall, "return;", 1),
		"returning primitive": strings.Replace(good, "__builtin_trap();", "return;", 1),
		"missing guard":       strings.TrimPrefix(good, koichirochecks.TerminalMacroGuard),
		"wrong jump":          strings.Replace(good, "goto kir_terminal_control;", "goto another_target;", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateTerminalShapes(code, 1); err == nil {
				t.Fatal("accepted an unproven terminal path")
			}
		})
	}
}
