package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendFreestandingNativeStructValues(t *testing.T) {
	frontend := buildFrontend(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	source := sourcecompiler.Options{
		Frontend: frontend, Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Freestanding: true,
		SourceFile:                   filepath.Join("testdata", "freestanding_native_struct", "main.pome"),
		FreestandingMaxArrayElements: 48, FreestandingMaxRecordFields: 57,
	}
	// The independent reference may let its compiler use the hosted C runtime.
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_2", "", "58\n")
	for _, limits := range [][2]uint64{{0, 57}, {47, 57}, {48, 0}, {48, 56}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "bounded value signature") {
			t.Fatalf("native struct values accepted with caps %v: %v", limits, err)
		}
	}
}
