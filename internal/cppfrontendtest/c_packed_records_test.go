package cppfrontendtest

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCPackedRecordLayouts(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_packed_records")
	if err != nil {
		t.Fatal(err)
	}
	opts := cImportOptions(t, dir, filepath.Join(t.TempDir(), "program"))
	opts.Output = ""
	source := opts.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"sizeof(struct ::PackedReading) == 9ULL",
		"alignof(struct ::PackedReading) == 1ULL",
		"offsetof(struct ::PackedReading, serial) == 1ULL",
		"offsetof(struct ::PackedReading, items) == 5ULL",
		"sizeof(struct ::PackedFrame) == 18ULL",
		"alignof(struct ::PackedFrame) == 2ULL",
		"offsetof(struct ::PackedFrame, token) == 2ULL",
		"offsetof(struct ::PackedFrame, reading) == 6ULL",
		"offsetof(struct ::PackedFrame, trailer) == 16ULL",
	} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("packed C layout guard missing: %s", want)
		}
	}
	var log bytes.Buffer
	if err := nativebuild.Check(context.Background(), opts, &log); err != nil {
		t.Fatalf("matching record layout: %v\n%s", err, &log)
	}
	for _, tc := range []struct{ define, diagnostic string }{
		{"POME_TEST_PACK_MISMATCH", "size of struct PackedFrame"},
		{"POME_TEST_MEMBER_MISMATCH", "offset of struct PackedReading.tag"},
	} {
		t.Run(tc.define, func(t *testing.T) {
			opts.Source.CPPDefines = []string{tc.define}
			log.Reset()
			err := nativebuild.Check(context.Background(), opts, &log)
			if err == nil || !strings.Contains(err.Error()+log.String(), "C record layout mismatch: "+tc.diagnostic) {
				t.Fatalf("mismatched C++ layout was not rejected: %v\n%s", err, &log)
			}
		})
	}
}
