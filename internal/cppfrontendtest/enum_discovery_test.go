package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendEnumDiscovery(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir"}, bytes.NewBufferString(nativeEnumSource()))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	input, want := nativeEnumVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("46 discovered bindings; 64 × 179 observations match handwritten Go across eight enum widths")
}

func TestCPPFrontendEnumDiscoveryModules(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	worker := strings.Replace(nativeEnumSource(), "function Evaluate", "export function Evaluate", 1) + `export function Make(value:uint8):EU8{return enumFromValue<EU8>(value);}`
	main := `import {Make,Evaluate as Work} from "./worker.kirsrc";function Evaluate(x:uint64,y:uint64):[179]uint64{const mode=Make(uint8(x));if(enumValue(mode)!=uint8(x)){return Work(0,0);}return Work(x,y);}function result():int64{return int64(Evaluate(20,22)[178])+40;}`
	m := standardTextModule(t, map[string]string{"worker.kirsrc": worker, "main.kirsrc": main}, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	input, want := nativeEnumVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O2", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendEnumDiscoveryLibrary(t *testing.T) {
	checkNativeEnumLibrary(t, discoverEnumCatalog(t))
}

func TestCPPFrontendEnumDiscoveryCLI(t *testing.T) {
	p, _ := enumDiscoveryPlan(t)
	d := t.TempDir()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(d, "selections.json")
	if err = os.WriteFile(plan, b, 0600); err != nil {
		t.Fatal(err)
	}
	var catalog, diagnostic bytes.Buffer
	if err = bindingcli.Run(context.Background(), []string{"-plan", plan, "-I", "testdata"}, &catalog, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(d, "main.kirsrc")
	if err = os.WriteFile(source, []byte(`import cpp {HighU8,EchoU8} from "enums";function result():int64{return int64(enumValue(EchoU8(HighU8())))-213;}`), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-executable", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, output.Bytes(), "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
	output.Reset()
	if err = sourcecli.Run("pomeranian", []string{"-I", "testdata", "-frontend", buildFrontend(t), "-cpp-bindings", path, "-emit", "kir", source}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	if _, err = kir.Decode(output.Bytes()); err != nil {
		t.Fatal(err)
	}
}
