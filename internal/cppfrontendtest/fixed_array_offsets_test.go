package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendFixedArrayOffsets(t *testing.T) {
	dir := filepath.Join("testdata", "fixed_array_offsets")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"offsetOf requires a fixed array with contiguous storage",
		"sizeof(kir_layout_element) * 2ULL", "offsetof(kir_layout_type, words[1])", "offsetof(kir_layout_type, F1)"} {
		if !bytes.Contains(cpp, []byte(expected)) {
			t.Fatalf("missing fixed array layout expression %q", expected)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable, source.Freestanding = false, true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 6, 18
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "", want)
	for _, limits := range [][2]uint64{{5, 18}, {6, 17}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "layout query type is outside the freestanding core") {
			t.Fatalf("array layout query accepted with caps %v: %v", limits, err)
		}
	}
}

func TestCPPFrontendFixedArrayOffsetRejections(t *testing.T) {
	const declarations = `type Cell = struct { x: uint64 }
type Grid = Cell[2][3]
type Envelope = { cells: uint16[2] }
function choose(): int64 { return 0 }
`
	frontend := buildFrontend(t)
	for _, tc := range []struct{ typ, path, diagnostic string }{
		{"Grid", "[2][0]", "offsetOf array index out of bounds"},
		{"Grid", "[1][3]", "offsetOf array index out of bounds"},
		{"Grid", "[0][0][0]", "offsetOf indices require a fixed array dimension"},
		{"Grid", "[0].[0]", "offsetOf requires a field or array index path"},
		{"Grid", "[0][0].missing", "unknown native struct member"},
		{"Grid", "[choose()][0]", "cannot call a runtime function"},
		{"Grid", "[local][0]", "module constant"},
		{"uint16[0]", "[0]", "offsetOf array index out of bounds"},
		{"uint32", "[0]", "offsetOf indices require a fixed array dimension"},
		{"Envelope", "cells[2]", "offsetOf array index out of bounds"},
	} {
		t.Run(tc.typ+"/"+tc.path, func(t *testing.T) {
			program := declarations + `function result(): int64 { const local = 1; return offsetOf<` + tc.typ + `>(` + tc.path + `); }`
			out, diagnostic, err := invoke(t, frontend, program)
			if err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("expected source rejection containing %q: %v\n%s", tc.diagnostic, err, diagnostic)
			}
		})
	}
}
