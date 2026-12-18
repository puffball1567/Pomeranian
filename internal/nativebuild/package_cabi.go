package nativebuild

import (
	"debug/elf"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func packageHeaders(h sourcecompiler.LibraryHeaders, shared bool) map[string][]byte {
	files := make(map[string][]byte)
	if !shared {
		files[".hpp"] = h.CPP
	}
	if len(h.C) != 0 {
		files[".h"] = h.C
	}
	return files
}

// Restrict the dynamic interface to names already validated by the KIR C emitter.
func writeExportMap(dir string, symbols []string) error {
	var script strings.Builder
	script.WriteString("{\n  global:\n")
	for _, name := range symbols {
		if !packageName.MatchString(name) {
			return fmt.Errorf("invalid C export %q", name)
		}
		fmt.Fprintf(&script, "    %q;\n", name)
	}
	script.WriteString("  local: *;\n};\n")
	return os.WriteFile(filepath.Join(dir, "exports.map"), []byte(script.String()), 0600)
}

// Inspect the installed ELF without loading it. Undefined symbols are imports.
func checkSharedExports(path string, expected []string) error {
	image, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("read shared library: %w", err)
	}
	defer image.Close()
	if image.Type != elf.ET_DYN || image.Machine != elf.EM_X86_64 || image.Class != elf.ELFCLASS64 {
		return fmt.Errorf("expected a Linux x86-64 shared library")
	}
	symbols, err := image.DynamicSymbols()
	if err != nil {
		return err
	}
	var actual []string
	for _, sym := range symbols {
		if sym.Section == elf.SHN_UNDEF || elf.ST_BIND(sym.Info) == elf.STB_LOCAL {
			continue
		}
		if elf.ST_TYPE(sym.Info) != elf.STT_FUNC {
			return fmt.Errorf("unexpected exported data symbol %q", sym.Name)
		}
		actual = append(actual, sym.Name)
	}
	want := slices.Clone(expected)
	slices.Sort(want)
	slices.Sort(actual)
	if !slices.Equal(want, actual) {
		return fmt.Errorf("shared library exports %q differ from export c declarations %q", actual, want)
	}
	return nil
}
