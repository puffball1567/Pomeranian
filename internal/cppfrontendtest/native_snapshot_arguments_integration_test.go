package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"testing"
)

func TestCPPFrontendNativeSnapshotArgumentsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-I", nativeSnapshotArgumentDirectory, "-frontend", buildFrontend(t), "-cpp-bindings", nativeSnapshotArgumentCatalog(t), "-executable", nativeSnapshotArgumentDirectory + "/main.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind"}, "-I"+nativeSnapshotArgumentDirectory)
}
