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
	"sort"
	"strconv"
	"strings"
)

// Stage bridge sources separately so mandatory file annotations never edit
// user files. Keep quoted includes relative to each original source.
func (o Options) checkBridges(ctx context.Context, stage string, flags []string, log io.Writer) ([]checkedUnit, error) {
	// The generated unit is always checked first. Acquire shared bridge
	// keys in a stable order across targets, but preserve the link order.
	order := make([]int, len(o.CPPSources))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return o.CPPSources[order[i]] < o.CPPSources[order[j]] })
	units := make([]checkedUnit, len(order))
	for pos, i := range order {
		file := o.CPPSources[i]
		if file == o.Source.SourceFile || pos > 0 && file == o.CPPSources[order[pos-1]] {
			return nil, fmt.Errorf("duplicate native build input %s", file)
		}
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
		u := checkedUnit{path: filepath.Join(dir, "bridge.cpp"), flags: o.bridgeFlags(file, flags)}
		if err = koichirogate.WriteImplementation(u.path, input); err != nil {
			return nil, err
		}
		if u.digest, err = bundle.Digest(u.path); err != nil {
			return nil, err
		}
		if err = o.verifyUnit(ctx, &u, sourcecompiler.Implementation{Checks: checks}, file, log); err != nil {
			return nil, fmt.Errorf("bridge %s: %w", file, err)
		}
		units[i] = u
	}
	return units, nil
}

// Use the same resolved flags for preprocessing, verification, syntax checks
// and code generation. Keep private include paths ahead of shared ones.
func (o Options) bridgeFlags(file string, shared []string) []string {
	flags := []string{"-iquote", filepath.Dir(file)}
	lib, ok := o.CPPLibraries[file]
	if !ok {
		return append(flags, shared...)
	}
	for _, dir := range lib.IncludeDirs {
		flags = append(flags, "-I"+dir)
	}
	for _, flag := range shared {
		switch {
		case strings.HasPrefix(flag, "-std=") && lib.Standard != "":
			flag = "-std=" + lib.Standard
		case strings.HasPrefix(flag, "-O") && lib.Optimization != nil:
			flag = "-O" + strconv.Itoa(*lib.Optimization)
		}
		flags = append(flags, flag)
	}
	for _, def := range lib.CPPDefines {
		flags = append(flags, "-D"+def)
	}
	return flags
}
