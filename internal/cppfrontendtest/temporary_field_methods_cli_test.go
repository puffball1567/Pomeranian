package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"testing"
)

func TestCPPFrontendTemporaryFieldMethodsCLI(t *testing.T) {
	var output, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/temporary-field-methods.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(output.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
