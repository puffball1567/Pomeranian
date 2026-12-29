package nativebuild

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"path/filepath"
)

type checkedUnit struct {
	slot              objectSlot
	path, digest      string
	flags             []string
	freestandingAudit string
	mmio              *checkedUnit
}

func checkSource(ctx context.Context, o Options, work string, log io.Writer) (checkedUnit, error) {
	var unit checkedUnit
	implementation, err := sourcecompiler.GenerateForNativeCheck(ctx, o.Source)
	if err != nil {
		if ctx.Err() != nil {
			return unit, fmt.Errorf("source generation: %w", ctx.Err())
		}
		return unit, err
	}
	if implementation.MMIO != nil && !o.Object {
		return unit, fmt.Errorf("MMIO requires a checked object build")
	}
	unit.path = filepath.Join(work, "program.cpp")
	switch {
	case implementation.MMIO != nil:
		unit.freestandingAudit = "MMIO"
	case implementation.FreestandingAtomics:
		unit.freestandingAudit = "atomic"
	case implementation.FreestandingAggregateAudit != "":
		unit.freestandingAudit = implementation.FreestandingAggregateAudit
	}
	if err = koichirogate.WriteImplementation(unit.path, implementation.CPP); err != nil {
		return unit, err
	}
	unit.digest, err = bundle.Digest(unit.path)
	if err != nil {
		return unit, err
	}
	unit.flags = append([]string{"-std=c++20", fmt.Sprintf("-O%d", o.Optimize)}, o.Source.CPPDefinitionFlags()...)
	if o.Source.DebugLocations {
		unit.flags = append(unit.flags, "-g", "-gdwarf-4")
	}
	if implementation.NativeThreads {
		unit.flags = append(unit.flags, "-pthread")
	}
	if o.Source.Freestanding {
		unit.flags = append(unit.flags, "-ffreestanding")
	}
	if unit.freestandingAudit != "" {
		unit.flags = append(unit.flags, "-fno-exceptions")
	}
	for _, dir := range o.IncludeDirs {
		unit.flags = append(unit.flags, "-I"+dir)
	}
	if err = o.verifyUnit(ctx, &unit, implementation, o.Source.SourceFile, log); err != nil {
		return unit, err
	}
	if implementation.MMIO != nil {
		unit.mmio, err = checkMMIO(ctx, o, work, *implementation.MMIO, log)
		if err != nil {
			return unit, err
		}
	}
	return unit, unchanged(unit.path, unit.digest)
}

func verifyImplementation(ctx context.Context, implementation sourcecompiler.Implementation, checker, path, work, compileCommands string, flags []string, log io.Writer) error {
	summary, err := koichirogate.Verify(ctx, koichirogate.Options{
		Tool: checker, Files: []string{path}, WorkDir: work, ClangFlags: flags, CompileCommands: compileCommands, Checks: implementation.Checks,
		ReviewNotes: implementation.ReviewNotes, ReviewLog: log,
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
	})
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("native verification: %w", ctx.Err())
		}
		if implementation.DebugLocations {
			return sourcecompiler.LocateKoichiroError(path, err)
		}
		return err
	}
	_, err = fmt.Fprintln(log, summary)
	return err
}

func unchanged(path, digest string) error {
	current, err := bundle.Digest(path)
	if err != nil || current != digest {
		return fmt.Errorf("generated translation unit changed during verification/build: %s", filepath.Base(path))
	}
	return nil
}
