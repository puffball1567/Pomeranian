package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendClassDiscoveryCLI(t *testing.T) {
	checkClassDiscoveryKoichiro(t)
	d := t.TempDir()
	plan := filepath.Join(d, "selections.json")
	if err := os.WriteFile(plan, classDiscoveryPlanJSON(t), 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic bytes.Buffer
	if err := bindingcli.Run(context.Background(), []string{"-plan", plan, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(d, "main.kirsrc")
	if err := os.WriteFile(source, []byte(classDiscoverySource), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
