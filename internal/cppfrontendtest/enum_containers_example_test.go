package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendEnumContainersExample(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("../../examples/native-enum-containers/modes.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "modes.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var output, diagnostic bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", "../../examples/native-enum-containers", "-frontend", buildFrontend(t), "-executable", "../../examples/native-enum-containers/main.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-I../../examples/native-enum-containers")
}
