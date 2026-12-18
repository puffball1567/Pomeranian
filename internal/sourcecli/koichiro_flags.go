package sourcecli

import (
	"flag"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
)

// CPPDefinesFlag registers build definitions used by the checker and compiler.
func CPPDefinesFlag(flags *flag.FlagSet, o *sourcecompiler.Options) {
	flags.Func("D", "C++ preprocessor definition NAME or NAME=TOKEN (repeatable)", func(value string) error {
		o.CPPDefines = append(o.CPPDefines, value)
		return nil
	})
}

// KoichiroChecksFlag adds required axes to the source and project requirements.
func KoichiroChecksFlag(f *flag.FlagSet, o *sourcecompiler.Options) {
	f.Func("koichiro-checks", "required Koichiro checks: bounds,initialisation,locks,taggedUnions,references", func(value string) error {
		names := strings.Split(value, ",")
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
		}
		checks, err := koichirochecks.Parse(names)
		if err != nil {
			return err
		}
		o.KoichiroChecks |= checks
		return nil
	})
}
