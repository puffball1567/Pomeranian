package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendEnumOperationsExample(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("../../examples/native-enum-objects/device.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "device.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var catalog, diagnostic, output bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", "../../examples/native-enum-objects/selections.json", "-I", "../../examples/native-enum-objects"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err = sourcecli.Run("pomeranian", []string{"-I", "../../examples/native-enum-objects", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", "../../examples/native-enum-objects/main.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-I../../examples/native-enum-objects")
}
