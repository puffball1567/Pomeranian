package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeSnapshotArgumentDirectory = "../../examples/native-snapshot-arguments"

func nativeSnapshotArgumentPlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	h, err := os.ReadFile(nativeSnapshotArgumentDirectory + "/api.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeSnapshotArgumentDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeSnapshotArgumentCatalog(t *testing.T) string {
	t.Helper()
	p := nativeSnapshotArgumentPlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeSnapshotArgumentDirectory}}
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
