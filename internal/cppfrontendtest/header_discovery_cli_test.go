package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendHeaderDiscoveryCLI(t *testing.T) {
	checkDiscoveryHeadersKoichiro(t)
	d := t.TempDir()
	p := headerDiscoveryPlan()
	p.Functions = p.Functions[11:12]
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(d, "plan.json")
	if err = os.WriteFile(plan, b, 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", plan, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	if _, err = cppbindings.Decode(bytes.NewReader(catalog.Bytes())); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(d, "main.kirsrc")
	if err = os.WriteFile(source, []byte(`import cpp {Mix} from "discovered";function result():int64{return int64(Mix(20,13));}`), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
	output.Reset()
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-emit", "kir", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err)
	}
	if _, err = kir.Decode(output.Bytes()); err != nil {
		t.Fatal(err)
	}
}
