package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
)

func validKoichiroTerminal(s Statement) bool {
	if s.KoichiroAdopts || s.KoichiroGotoFinally || s.KoichiroGotoBackward ||
		s.KoichiroCopy || s.KoichiroMem || s.KoichiroAllocator || s.KoichiroMove || len(s.KoichiroCalls) != 0 {
		return false
	}
	return s.Op == "trap" || s.Op == "discard" && s.Value != nil && s.Value.Op == "runtime-assert"
}

// KoichiroTerminalCount counts compiler-owned labeled fail-stop paths.
func (m Module) KoichiroTerminalCount() int {
	var visit func([]Statement) int
	visit = func(body []Statement) int {
		count := 0
		for _, s := range body {
			if s.KoichiroGotoNoreturn {
				count++
			}
			for _, nested := range statementBodies(s) {
				count += visit(nested)
			}
		}
		return count
	}
	count := 0
	for _, f := range m.Functions {
		count += visit(f.Body)
	}
	return count
}

// A jump within the terminal's own lexical scope preserves trap semantics.
// A jump to a shared function-tail label could run destructors on the way.
func emitCPPKoichiroTerminal(symbol string, localIndex *int, padding string) string {
	label := fmt.Sprintf("%s%x_%d", koichirochecks.TerminalLabelPrefix, symbol, *localIndex)
	*localIndex++
	return fmt.Sprintf("%[1]sgoto %[2]s;\n%[1]s// @goto_noreturn\n%[1]s%[2]s:\n%[1]s%[3]s\n",
		padding, label, koichirochecks.TerminalCall)
}
