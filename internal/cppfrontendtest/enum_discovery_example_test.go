package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendEnumDiscoveryExample(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("../../examples/native-enums/modes.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "modes.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var catalog, diagnostic bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", "../../examples/native-enums/selections.json", "-I", "../../examples/native-enums"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../../examples/native-enums/main.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: path, Emit: "kir"}, bytes.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	again, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil || !bytes.Equal(cpp, again) {
		t.Fatal("enum example output changed", err)
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-I../../examples/native-enums")
}
