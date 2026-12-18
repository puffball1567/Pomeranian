package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeMemberTemplateCLI(t *testing.T) {
	const dir = "../../examples/native-member-templates"
	header, err := os.ReadFile(dir + "/cell.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "cell.cpp")
	if err := os.WriteFile(unit, bytes.Replace(header, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}
