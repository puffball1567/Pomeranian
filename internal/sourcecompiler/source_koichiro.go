package sourcecompiler

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
)

func withKoichiroChecks(module kir.Module, requested koichirochecks.Set) (kir.Module, error) {
	existing, err := koichirochecks.Parse(module.KoichiroChecks)
	if err != nil {
		return kir.Module{}, err
	}
	module.KoichiroChecks = (existing | requested).Names()
	return module, nil
}

func emitVerifiedSource(ctx context.Context, o Options, module kir.Module) ([]byte, error) {
	if o.Koichiro == "" {
		return nil, fmt.Errorf("source Koichiro verification requires -koichiro or KIR_KOICHIRO")
	}
	tool, err := exec.LookPath(o.Koichiro)
	if err != nil {
		return nil, fmt.Errorf("source Koichiro executable: %w", err)
	}
	tool, err = filepath.Abs(tool)
	if err != nil {
		return nil, err
	}
	implementation := o
	implementation.Emit, implementation.Header, implementation.CABIHeader = "cpp", false, false
	cpp, err := Emit(implementation, module)
	if err != nil {
		return nil, err
	}
	checks, err := module.SourceKoichiroChecks()
	if err != nil {
		return nil, err
	}
	moves, owns := module.KoichiroOwnershipContractCounts()
	if err := checkImplementation(ctx, o, tool, Implementation{
		CPP: cpp, Checks: checks, ReviewNotes: module.KoichiroReviewNotes(), LockOrders: module.KoichiroLockOrders(), MoveContracts: moves, OwnsContracts: owns,
		NativeThreads:              module.RequiresNativeThreads(),
		FreestandingAtomics:        o.Freestanding && module.UsesAtomics(),
		FreestandingAggregateAudit: freestandingAggregateAudit(module, o.Freestanding),
		LockRequirements:           module.KoichiroLockRequirements(),
		ReallocCount:               module.KoichiroReallocCount(),
		UnsafeReviewCount:          module.KoichiroUnsafeReviewCount(),
		OverlayContracts:           module.KoichiroOwnershipOverlayCount(),
		ContractPackages:           module.KoichiroContractPackages(),
		BoxCopy:                    module.HasKoichiroBoxCopy(), BoxMem: module.HasKoichiroBoxMem(),
		BoxAllocator:    module.HasKoichiroBoxAllocator(),
		FreesParameters: module.KoichiroFreesCount(),
		BoxAdoptionIDs:  module.KoichiroBoxAdoptionIDs(),
		BoxFinallyIDs:   module.KoichiroBoxFinallyIDs(),
		BoxEscapeIDs:    module.KoichiroBoxEscapeIDs(),
		BoxMove:         module.HasKoichiroBoxMove(), BoxRAII: module.HasKoichiroBoxRAII(),
		CallTargetSets:  module.KoichiroCallsCount(),
		BackwardLoops:   module.KoichiroBackwardLoopCount(),
		TerminalPaths:   module.KoichiroTerminalCount(),
		VariantPayloads: module.KoichiroVariantPayloads(),
		ArrayArenas:     module.KoichiroArrayArenas(),
	}); err != nil {
		return nil, err
	}
	if o.Emit == "cpp" && !o.Header && !o.CABIHeader {
		return cpp, nil
	}
	return Emit(o, module)
}

func checkImplementation(ctx context.Context, o Options, tool string, implementation Implementation) error {
	work, err := os.MkdirTemp("", "pomec-source-koichiro-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	path := filepath.Join(work, "program.cpp")
	if err := koichirogate.WriteImplementation(path, implementation.CPP); err != nil {
		return err
	}
	before, err := bundle.Digest(path)
	if err != nil {
		return err
	}
	flags := append([]string{"-std=c++20"}, o.CPPDefinitionFlags()...)
	if implementation.NativeThreads {
		flags = append(flags, "-pthread")
	}
	if o.KoichiroTarget != "" {
		flags = append(flags, "--target="+o.KoichiroTarget)
	}
	if o.KoichiroSysroot != "" {
		abs, err := filepath.Abs(o.KoichiroSysroot)
		if err != nil {
			return err
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("Koichiro sysroot is not a directory: %s", o.KoichiroSysroot)
		}
		flags = append(flags, "--sysroot="+abs)
	}
	if o.Freestanding {
		flags = append(flags, "-ffreestanding")
	}
	if implementation.FreestandingAtomics || implementation.FreestandingAggregateAudit != "" {
		flags = append(flags, "-fno-exceptions")
	}
	dirs := append([]string(nil), o.KoichiroIncludeDirs...)
	if o.CPPBindings != "" {
		dirs = append(dirs, filepath.Dir(o.CPPBindings))
	}
	for _, dir := range dirs {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		flags = append(flags, "-I"+abs)
	}
	if _, err := koichirogate.Verify(ctx, koichirogate.Options{
		Tool: tool, Files: []string{path}, WorkDir: work, ClangFlags: flags, Checks: implementation.Checks,
		ReviewNotes: implementation.ReviewNotes, ReviewLog: o.KoichiroReviewLog,
		LockOrders:        implementation.LockOrders,
		LockRequirements:  implementation.LockRequirements,
		ReallocCount:      implementation.ReallocCount,
		UnsafeReviewCount: implementation.UnsafeReviewCount,
		MoveContracts:     implementation.MoveContracts,
		OwnsContracts:     implementation.OwnsContracts,
		OverlayContracts:  implementation.OverlayContracts,
		ContractPackages:  implementation.ContractPackages,
		BoxCopy:           implementation.BoxCopy,
		BoxMem:            implementation.BoxMem,
		BoxAllocator:      implementation.BoxAllocator,
		FreesParameters:   implementation.FreesParameters,
		BoxAdoptionIDs:    implementation.BoxAdoptionIDs,
		BoxFinallyIDs:     implementation.BoxFinallyIDs,
		BoxEscapeIDs:      implementation.BoxEscapeIDs,
		BoxMove:           implementation.BoxMove,
		BoxRAII:           implementation.BoxRAII,
		CallTargetSets:    implementation.CallTargetSets,
		BackwardLoops:     implementation.BackwardLoops,
		TerminalPaths:     implementation.TerminalPaths,
		VariantPayloads:   implementation.VariantPayloads,
		ArrayArenas:       implementation.ArrayArenas,
	}); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if o.DebugLocations {
			err = LocateKoichiroError(path, err)
		}
		return fmt.Errorf("source Koichiro verification: %w", err)
	}
	if after, err := bundle.Digest(path); err != nil || before != after {
		return fmt.Errorf("generated C++ changed during source verification")
	}
	return ctx.Err()
}
