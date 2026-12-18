package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"strings"
)

type CPPLockHelper struct {
	Helper string `json:"helper"`
	Lock   string `json:"lock"`
}

type CPPLockHandoff struct {
	Acquires     CPPLockHelper `json:"acquires"`
	RequiresLock CPPLockHelper `json:"requires_lock"`
	Releases     CPPLockHelper `json:"releases"`
}

func (h CPPLockHandoff) helpers() [3]CPPLockHelper {
	return [3]CPPLockHelper{h.Acquires, h.RequiresLock, h.Releases}
}

func (h CPPLockHandoff) validate(symbol string) error {
	seen := map[string]bool{symbol: true}
	field := ""
	for _, h := range h.helpers() {
		parameter, member, _ := strings.Cut(h.Lock, "->")
		if !isCIdentifier(h.Helper) || !isCIdentifier(parameter) || !isCIdentifier(member) {
			return fmt.Errorf("lock hand-off requires @acquires, @requires_lock and @releases on named native helpers with parameter->field operands")
		}
		if seen[h.Helper] || (field != "" && member != field) {
			return fmt.Errorf("lock hand-off requires distinct helpers on the same mutex field")
		}
		seen[h.Helper] = true
		field = member
	}
	return nil
}

func hasCPPLockHandoff(functions []Function) bool {
	for _, f := range functions {
		if f.CPPLocks != nil && f.CPPLocks.Handoff != nil {
			return true
		}
	}
	return false
}

func cppLockRequirements(functions []Function) []koichirochecks.LockRequirement {
	seen := make(map[koichirochecks.LockRequirement]bool)
	var requirements []koichirochecks.LockRequirement
	for _, f := range functions {
		if f.CPPLocks == nil || f.CPPLocks.Handoff == nil {
			continue
		}
		helper := f.CPPLocks.Handoff.RequiresLock
		requirement := koichirochecks.LockRequirement{Helper: helper.Helper, Lock: helper.Lock}
		if !seen[requirement] {
			requirements = append(requirements, requirement)
			seen[requirement] = true
		}
	}
	return requirements
}

func (m Module) KoichiroLockRequirements() []koichirochecks.LockRequirement {
	return cppLockRequirements(m.Functions)
}
