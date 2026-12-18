package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeClassTemplatesCLI(t *testing.T) {
	const dir = "../../examples/native-class-templates"
	header, err := os.ReadFile(dir + "/registers.hpp")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "registers.cpp")
	if err := os.WriteFile(p, []byte(strings.TrimPrefix(string(header), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, p)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}
