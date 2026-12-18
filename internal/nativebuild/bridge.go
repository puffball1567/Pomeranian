package nativebuild

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// Stage bridge sources separately so mandatory file annotations never edit
// user files. Keep quoted includes relative to each original source.
func (o Options) checkBridges(ctx context.Context, stage string, flags []string, log io.Writer) ([]checkedUnit, error) {
	var units []checkedUnit
	for i, file := range o.CPPSources {
		dir := filepath.Join(stage, fmt.Sprintf("bridge-%d", i))
		if err := os.Mkdir(dir, 0700); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		checks := o.Source.KoichiroChecks
		input := append([]byte("#line 1 "+strconv.Quote(file)+"\n"), data...)
		input = (checks &^ koichirochecks.Mandatory).Annotate(input)
		u := checkedUnit{path: filepath.Join(dir, "bridge.cpp"), flags: append([]string{"-iquote", filepath.Dir(file)}, flags...)}
		if err = koichirogate.WriteImplementation(u.path, input); err != nil {
			return nil, err
		}
		if u.digest, err = bundle.Digest(u.path); err != nil {
			return nil, err
		}
		if err = o.verifyUnit(ctx, &u, sourcecompiler.Implementation{Checks: checks}, file, log); err != nil {
			return nil, fmt.Errorf("bridge %s: %w", file, err)
		}
		units = append(units, u)
	}
	return units, nil
}
