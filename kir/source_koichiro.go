package kir

import "github.com/puffball1567/pomeranian/internal/koichirochecks"

// NeedsSourceKoichiro reports an explicit obligation on the generated C++ unit.
func (m Module) NeedsSourceKoichiro() bool {
	if len(m.KoichiroChecks) != 0 || moduleUsesType(m, isTaggedUnion) || moduleUsesType(m, isNativeUnion) || moduleUsesType(m, isNativeStruct) {
		return true
	}
	if len(nativeEnumMemberNames(m)) != 0 {
		return true
	}
	for _, function := range m.Functions {
		if function.hasCPPAliasParameters() || function.SourceKoichiro || len(function.KoichiroChecks) != 0 || function.hasSourceContracts() ||
			function.CPPReturnsInto != "" || function.hasCPPPointerNullability() || function.CPPList != nil || function.KoichiroReview != "" ||
			function.KoichiroBoxRAII || function.CPPLocks != nil || function.CPPJump != nil ||
			function.CPPRealloc != nil || function.CPPDistinct != nil || function.CPPRefcounted != nil || function.CPPUnsafeRelease != "" {
			return true
		}
	}
	return m.HasKoichiroBoxCopy() || m.HasKoichiroBoxMem() || m.HasKoichiroBoxAllocator() || m.HasKoichiroBoxMove() ||
		m.hasKoichiroStatement(func(s Statement) bool {
			return s.Destructor || s.CPPAlias != "" || s.KoichiroAdopts || s.KoichiroGotoFinally || s.KoichiroGotoBackward || s.KoichiroGotoNoreturn ||
				s.KoichiroVariant || s.KoichiroEscapes || s.KoichiroArena || s.KoichiroArenaAlloc
		}) ||
		m.KoichiroCallsCount() != 0
}

func (m Module) hasKoichiroStatement(match func(Statement) bool) bool {
	for _, f := range m.Functions {
		if statementsMatchKoichiro(f.Body, match) {
			return true
		}
	}
	return false
}

func statementsMatchKoichiro(body []Statement, match func(Statement) bool) bool {
	for _, s := range body {
		if match(s) {
			return true
		}
		for _, nested := range statementBodies(s) {
			if statementsMatchKoichiro(nested, match) {
				return true
			}
		}
	}
	return false
}

// SourceKoichiroChecks collects the requirements of a validated module.
func (m Module) SourceKoichiroChecks() (koichirochecks.Set, error) {
	result, err := koichirochecks.Parse(m.KoichiroChecks)
	if err != nil {
		return 0, err
	}
	if m.hasKoichiroStatement(func(s Statement) bool { return s.Destructor || s.CPPAlias != "" }) || usesNativeViews(m) {
		result |= koichirochecks.References
	}
	if m.KoichiroCallsCount() != 0 {
		result |= koichirochecks.Locks
	}
	if m.hasKoichiroStatement(func(s Statement) bool { return s.KoichiroVariant }) || moduleUsesType(m, isTaggedUnion) {
		result |= koichirochecks.TaggedUnions
	}
	for _, function := range m.Functions {
		checks, err := koichirochecks.Parse(function.KoichiroChecks)
		if err != nil {
			return 0, err
		}
		result |= checks
		if function.hasCPPAliasParameters() || len(function.ReferenceEffects) != 0 || function.CPPReturnsInto != "" {
			result |= koichirochecks.References
		}
		if function.CPPLocks != nil {
			result |= koichirochecks.Locks
		}
	}
	return result, nil
}

func appendSourceKoichiroChecks(module Module, code []byte) ([]byte, error) {
	checks, err := module.SourceKoichiroChecks()
	if err != nil {
		return nil, err
	}
	return checks.Annotate(code), nil
}
