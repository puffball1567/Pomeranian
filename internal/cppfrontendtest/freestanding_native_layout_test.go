package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/freestandingaudit"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendFreestandingNativeLayout(t *testing.T) {
	fixture := filepath.Join("testdata", "freestanding_native_layout")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), SourceFile: filepath.Join(fixture, "main.pome"), Emit: "cpp",
		Freestanding: true, FreestandingMaxArrayElements: 6, FreestandingMaxRecordFields: 35}
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "referenceLayout", "80\n8\n62\n70\n72\n1\n")
	for _, limits := range [][2]uint64{{0, 35}, {5, 35}, {6, 0}, {6, 34}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "layout query type is outside the freestanding core") {
			t.Fatalf("layout queries accepted with caps %v: %v", limits, err)
		}
	}
}

func checkFreestandingNativeStructObjects(t *testing.T, ctx context.Context, source sourcecompiler.Options, generatedEntry, referenceEntry, want string) {
	t.Helper()
	fixture := filepath.Dir(source.SourceFile)
	coreFlags := []string{"-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti"}
	reference := filepath.Join(fixture, "reference.cpp")
	driver := filepath.Join(fixture, "driver.cpp")
	checkNativeOwnerKoichiroFlags(t, coreFlags, reference)
	checkNativeOwnerKoichiroFlags(t, nil, driver)
	for _, opt := range []int{0, 2} {
		t.Run("O"+strconv.Itoa(opt), func(t *testing.T) {
			dir := t.TempDir()
			core := filepath.Join(dir, "native.o")
			oracle := filepath.Join(dir, "reference.o")
			binary := filepath.Join(dir, "compare")
			var log bytes.Buffer
			if err := nativebuild.Build(ctx, nativebuild.Options{
				Source: source, Object: true, Output: core, Koichiro: source.Koichiro, Optimize: opt,
			}, &log); err != nil {
				t.Fatalf("checked freestanding build: %v\n%s", err, &log)
			}
			args := append([]string{"-std=c++20", "-Wall", "-Wextra", "-Werror"}, coreFlags...)
			args = append(args, "-O"+strconv.Itoa(opt), "-c", reference, "-o", oracle)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("reference build: %v\n%s", err, out)
			}
			entries := map[string]string{core: generatedEntry}
			if referenceEntry != "" {
				entries[oracle] = referenceEntry
			}
			for path, entry := range entries {
				report, err := freestandingaudit.Inspect(path, "EM_X86_64", entry)
				if err != nil || report.TextBytes == 0 {
					t.Fatalf("%s object audit: %+v: %v", entry, report, err)
				}
			}
			if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", driver, core, oracle, "-o", binary).CombinedOutput(); err != nil {
				t.Fatalf("link layout comparison: %v\n%s", err, out)
			}
			out, err := exec.CommandContext(ctx, binary).CombinedOutput()
			if err != nil || string(out) != want {
				t.Fatalf("object comparison: %v\ngot %q, want %q", err, out, want)
			}
		})
	}
}
