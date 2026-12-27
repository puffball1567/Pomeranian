package sourcepackages

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Upgrade can leave the requested direct dependency's range. Children
// continue to use the requirements published by their respective parents.
func upgradeRequirement(previous dependency, selected string) string {
	constraint, _ := parseConstraint(previous.Requirement)
	version, _ := parseVersion(selected)
	if constraint.allows(version) {
		return previous.Requirement
	}
	precedence, _, _ := strings.Cut(selected, "+")
	return "^" + precedence
}

func previewChanges(w io.Writer, prefix string, before, after map[string]dependency) error {
	names := maps.Clone(before)
	if names == nil {
		names = map[string]dependency{}
	}
	maps.Copy(names, after)
	for _, name := range slices.Sorted(maps.Keys(names)) {
		old, next := before[name], after[name]
		from, to := old.Version, next.Version
		if from == "" {
			from = "(new)"
		}
		if to == "" {
			to = "(removed)"
		}
		details := ""
		if next.Requirement != "" {
			details = " [" + next.Requirement + "]"
		}
		if r := next.Native; r != nil {
			details += " " + r.Compiler
			if r.Standard != "" {
				details += " " + r.Standard
			}
			if r.CompilerVersion != "" {
				details += " compilerVersion=" + r.CompilerVersion
			}
			if r.Libc != "" {
				details += " " + r.Libc
			}
			if r.Stdlib != "" {
				details += " " + r.Stdlib
			}
			if r.Compiler != "" && r.Compiler != "clang" {
				details += " (unsupported hosted compiler)"
			}
		}
		if _, err := fmt.Fprintf(w, "%s%s %s -> %s%s\n", prefix, name, from, to, details); err != nil {
			return err
		}
		if old.Version != "" && next.Version != "" {
			if err := previewNativeChanges(w, old, next); err != nil {
				return err
			}
		}
		if err := previewChanges(w, prefix+name+"/", old.Children, next.Children); err != nil {
			return err
		}
	}
	return nil
}
