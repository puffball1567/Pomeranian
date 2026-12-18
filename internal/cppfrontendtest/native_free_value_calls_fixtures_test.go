package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeFreeValueDirectory = "../../examples/native-free-value-calls"

func nativeFreeValuePlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	h, err := os.ReadFile(nativeFreeValueDirectory + "/api.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeFreeValueDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeFreeValueCatalog(t *testing.T) string {
	t.Helper()
	p := nativeFreeValuePlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeValueDirectory}}
	b, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic native array catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
