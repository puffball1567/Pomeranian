package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeStringArrayDirectory = "../../examples/native-string-arrays"

func nativeStringArrayPlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	header, err := os.ReadFile(nativeStringArrayDirectory + "/api.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(header, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	data, err := os.ReadFile(nativeStringArrayDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return plan
}
func nativeStringArrayCatalog(t *testing.T) string {
	t.Helper()
	plan := nativeStringArrayPlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeStringArrayDirectory}}
	data, err := cppbindings.Discover(context.Background(), plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), plan, opts)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("nondeterministic string-array discovery", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
