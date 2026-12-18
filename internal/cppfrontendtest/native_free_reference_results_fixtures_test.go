package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeFreeReferenceDirectory = "../../examples/native-free-reference-results"

func nativeFreeReferencePlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	h, err := os.ReadFile(nativeFreeReferenceDirectory + "/api.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeFreeReferenceDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeFreeReferenceCatalog(t *testing.T) string {
	t.Helper()
	p := nativeFreeReferencePlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeReferenceDirectory}}
	b, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic free reference catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
