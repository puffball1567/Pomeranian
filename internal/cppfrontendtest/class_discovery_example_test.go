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

func TestCPPFrontendClassDiscoveryExample(t *testing.T) {
	d := t.TempDir()
	example := "../../examples/native-class-discovery"
	header, err := os.ReadFile(filepath.Join(example, "counter.hpp"))
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "counter.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var catalog, diagnostic bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", filepath.Join(example, "selections.json"), "-I", example}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", example, "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", filepath.Join(example, "main.kirsrc")}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-I"+example)
}
