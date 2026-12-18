package nativebuild

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/mmiogate"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func checkMMIO(ctx context.Context, o Options, work string, input mmiogate.Input, log io.Writer) (*checkedUnit, error) {
	unit := &checkedUnit{
		path:  filepath.Join(work, "mmio.c"),
		flags: []string{"-x", "c", "-std=c11", "-ffreestanding", fmt.Sprintf("-O%d", o.Optimize)},
	}
	if err := os.WriteFile(unit.path, input.Source, 0600); err != nil {
		return nil, err
	}
	var err error
	if unit.digest, err = bundle.Digest(unit.path); err != nil {
		return nil, err
	}
	if err = mmiogate.Verify(ctx, o.Koichiro, work, unit.path, unit.flags, input); err != nil {
		return nil, err
	}
	if err = unchanged(unit.path, unit.digest); err != nil {
		return nil, err
	}
	_, err = fmt.Fprintf(log, "Koichiro verified %d MMIO access definitions conditional on %q\n", len(input.Accesses), input.Assumption)
	return unit, err
}

func compileMMIO(ctx context.Context, compiler, work string, core checkedUnit, output string, log io.Writer) error {
	coreObject := filepath.Join(work, "core.o")
	if err := compile(ctx, compiler, work, core, coreObject, []string{"-c"}, log); err != nil {
		return err
	}
	deviceObject := filepath.Join(work, "mmio.o")
	if err := compile(ctx, compiler, work, *core.mmio, deviceObject, []string{"-c"}, log); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, compiler, "-nostdlib", "-r", coreObject, deviceObject, "-o", output)
	cmd.Dir, cmd.Stdout, cmd.Stderr = work, log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("combine MMIO object: %w", err)
	}
	return nil
}
