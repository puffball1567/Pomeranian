package cppbindings

import (
	"os"
	"path/filepath"
)

type discoveryLocation struct {
	File   string `json:"file"`
	Offset *int   `json:"offset"`
}

func (n enumProbeNode) enumSite() (enumDeclarationSite, bool, bool) {
	if n.Loc == nil || n.Loc.File == "" || n.Loc.Offset == nil || n.Range.Begin.Offset == nil || n.Range.End.Offset == nil {
		return enumDeclarationSite{}, false, false
	}
	path, err := filepath.Abs(n.Loc.File)
	if err != nil {
		return enumDeclarationSite{}, false, false
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return enumDeclarationSite{}, false, false
	}
	// Clang can omit the file on later locations in the same declaration.
	// Require the entire range to refer to the same directly spelled file.
	for _, point := range []discoveryLocation{n.Range.Begin, n.Range.End} {
		if point.File != "" && point.File != n.Loc.File {
			return enumDeclarationSite{}, false, false
		}
	}
	if *n.Range.Begin.Offset > *n.Loc.Offset || *n.Range.End.Offset < *n.Loc.Offset {
		return enumDeclarationSite{}, false, false
	}
	file, err := os.Open(path)
	if err != nil {
		return enumDeclarationSite{}, false, false
	}
	defer file.Close()
	// A definition's range ends at its closing brace, including an empty
	// definition. An opaque declaration ends at its last type token.
	var token [1]byte
	if _, err = file.ReadAt(token[:], int64(*n.Range.End.Offset)); err != nil {
		return enumDeclarationSite{}, false, false
	}
	return enumDeclarationSite{path, *n.Loc.Offset}, token[0] == '}', true
}
