package sourcepackages

import (
	"fmt"
	"io"
	"strings"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

// Older locks can contain only a declaration. Compare what can be resolved
// from the saved evidence without applying today's overrides to the old side.
func previewSelection(d dependency) nativecompat.Selection {
	if d.Native != nil {
		return *d.Native
	}
	r, err := d.Compatibility.Select(hostedTarget, nativecompat.Settings{})
	if err != nil {
		return nativecompat.Selection{}
	}
	return r
}

func previewNativeChanges(w io.Writer, before, after dependency) error {
	a, b := previewSelection(before), previewSelection(after)
	for _, field := range []struct{ name, old, next string }{
		{"compiler", a.Compiler, b.Compiler},
		{"compilerVersion", a.CompilerVersion, b.CompilerVersion},
		{"standard", a.Standard, b.Standard},
		{"stdlib", a.Stdlib, b.Stdlib},
		{"libc", a.Libc, b.Libc},
		{"unresolved", strings.Join(a.Missing, ","), strings.Join(b.Missing, ",")},
	} {
		if field.old == field.next {
			continue
		}
		if field.old == "" {
			field.old = "-"
		}
		if field.next == "" {
			field.next = "-"
		}
		if _, err := fmt.Fprintf(w, "  %s  %s -> %s\n", field.name, field.old, field.next); err != nil {
			return err
		}
	}
	return nil
}
