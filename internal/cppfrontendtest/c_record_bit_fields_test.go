package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCRecordBitFields(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_record_bit_fields")
	if err != nil {
		t.Fatal(err)
	}
	source := cImportOptions(t, dir, filepath.Join(t.TempDir(), "program")).Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	adapter := string(generated)
	for _, want := range []string{
		".readings = {{.delta = ", ".channel = ", ".enabled = ", "::shift_frame(",
		"status.readings[0].delta", "status.readings[1].quality",
		".data = {{.format = ", ".signed_large = ", ".offsets = {",
		"::exchange_envelope(", "status.data[1].trim", "status.data[0].offsets[1]",
		"::invert_flags(", "std::is_trivially_copy_constructible_v<struct ::CompactBits>",
	} {
		if !strings.Contains(adapter, want) {
			t.Errorf("missing C bit-field projection %q", want)
		}
	}
}
