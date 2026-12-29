package cppfrontendtest

import (
	"context"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendReturnedSpreadUpdates(t *testing.T) {
	generated, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: "testdata/record_spread_updates/main.pome", Emit: "cpp", Executable: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	code := string(generated)
	if strings.Count(code, "const auto kir_spread_update_") != 2 || !strings.Contains(code, "std::move((l") {
		t.Fatal("expected scalar replacements to be staged before moving the local array field")
	}
	if !strings.Contains(code, "kir_merge_result") {
		t.Fatal("call-bearing replacement must retain the normal spread snapshot")
	}
	checkScalarParity(t, "record_spread_updates")
}
