package sourcecompiler

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
)

func TestLocateKoichiroError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.cpp")
	unit := "// mandatory scopes\n" +
		"#line 12 \"src/a b.pome\" // pomec-source:5\n" +
		"  // adjacent annotation\n  call();\n" +
		"#line 1 \"<pomec-generated>\" // pomec-source:0\n  helper();\n"
	if err := os.WriteFile(path, []byte(unit), 0600); err != nil {
		t.Fatal(err)
	}
	report := &koichirogate.FindingsError{Findings: []koichirogate.Finding{
		{File: path, Line: 4, Code: "RED", Message: "mapped"},
		{File: path, Line: 6, Code: "RED", Message: "generated"},
		{File: filepath.Join(t.TempDir(), "header.hpp"), Line: 4, Code: "RED", Message: "different file"},
	}}
	got := LocateKoichiroError(path, report)
	if !errors.Is(got, report) || !strings.HasPrefix(got.Error(),
		"src/a b.pome:12:5: RED: mapped (generated C++ line 4)\n") ||
		strings.Count(got.Error(), ".pome:") != 1 {
		t.Fatal(got)
	}
}
