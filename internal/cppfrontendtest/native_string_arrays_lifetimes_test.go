package cppfrontendtest

import (
	"bytes"
	"os"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecli"
)

func TestCPPFrontendNativeStringArraysLifetimes(t *testing.T) {
	const fixture = "../../examples/native-string-lifetimes/"
	reference, err := os.ReadFile(fixture + "reference.cpp")
	if err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	args := []string{"-I", nativeStringArrayDirectory, "-frontend", buildFrontend(t),
		"-cpp-bindings", nativeStringArrayCatalog(t), "-executable", fixture + "main.pome"}
	if err := sourcecli.Run("pomec", args, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	// Both implementations check the snapshot, the replacement and the
	// number of owners released before starting the next iteration.
	modes := []string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}
	for _, tc := range []struct {
		name string
		code []byte
	}{{"reference", reference}, {"generated", out.Bytes()}} {
		t.Run(tc.name, func(t *testing.T) {
			checkMapNativeModes(t, tc.code, "", "1024\n", modes, "-I"+nativeStringArrayDirectory)
		})
	}
}
