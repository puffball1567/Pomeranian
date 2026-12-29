package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

var cStdioStreamFiles = []string{"stdio_api.h", "stdio.contracts.h", "main.pome", "pomec.json", "reference.c"}

func copyCStdioStreamFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range cStdioStreamFiles {
		data, err := os.ReadFile(filepath.Join("testdata", "c_stdio_streams", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// cStdioStreamInput supplies a scratch directory followed by stream contents.
// The contents cover an empty stream, one byte and odd and even lengths.
func cStdioStreamInput(dir string) string {
	return dir + "\n" + strings.Join([]string{"", "x", "hello", "ABCDEFGHIJ", "%d %s \\ tail"}, "\n") + "\n"
}

// FILE handles imported from <stdio.h> keep C ownership, positioning,
// buffering modes, EOF and error indicators. The Pomeranian program and a
// handwritten C program perform the same operations on the same inputs.
func TestCPPFrontendCStdioStreams(t *testing.T) {
	dir := copyCStdioStreamFixture(t)
	checkCReferenceKoichiro(t, dir, filepath.Join(dir, "reference.c"))
	reference := filepath.Join(dir, "reference")
	if out, err := exec.Command("clang", "-std=c17", "-Wall", "-Wextra", "-Werror", "-I"+dir,
		filepath.Join(dir, "reference.c"), "-o", reference).CombinedOutput(); err != nil {
		t.Fatalf("compile C reference: %v\n%s", err, out)
	}
	scratch := t.TempDir()
	input := cStdioStreamInput(scratch)
	cmd := exec.Command(reference)
	cmd.Stdin = strings.NewReader(input)
	wantBytes, err := cmd.Output()
	if err != nil {
		t.Fatalf("C reference: %v", err)
	}
	want := string(wantBytes)
	for _, fragment := range []string{"missing false\n", "buf full 0 -1 -1 65\n", "buf line 0 -1 65 10\n",
		"buf none 0 65 10 -1\n", "pos true 5 0 108 0 108 0 111 -1 5 0 8 0 104\n",
		"eof 5 true false 65 false 65 -1 true false true false\n", "err -1 true false false 104\n"} {
		if !strings.Contains(want, fragment) {
			t.Fatalf("C reference output lacks %q:\n%s", fragment, want)
		}
	}

	output := filepath.Join(dir, "program")
	opts := cImportOptions(t, dir, output)
	ctx := context.Background()
	source := opts.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	code := string(generated)
	for _, fragment := range []string{"::tmpfile(", "::fopen(", "::fclose(", "::fseek(", "::stream_buffering("} {
		if !strings.Contains(code, fragment) {
			t.Errorf("missing direct C call %q", fragment)
		}
	}
	if err := nativebuild.Build(ctx, opts, os.Stderr); err != nil {
		t.Fatal(err)
	}
	run := exec.Command(output)
	run.Stdin = strings.NewReader(input)
	if got, err := run.Output(); err != nil || string(got) != want {
		t.Fatalf("got %q, %v\nwant %q", got, err, want)
	}
	checkNativeModesWithObjects(t, generated, input, want, nil,
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, nil, "-I"+dir)
}

// Stream ownership errors are rejected before code generation or stop the
// program before C observes a leaked, replaced or truncated argument.
func TestCPPFrontendCStdioStreamRejections(t *testing.T) {
	imports := `import c { FILE, hasFILE, tmpfile, fclose, fgetc, fputs } from "cstdio";` + "\n"
	for _, c := range []struct {
		name, body, want string
		manual           bool
	}{
		{"read after fclose", `let f = tmpfile(); fclose(f); return int64(fgetc(f));`, "used after consume", false},
		{"second fclose", `let f = tmpfile(); fclose(f); fclose(f); return 0;`, "used after consume", false},
		{"unreleased stream", `let f = tmpfile(); return int64(fgetc(f));`, "never released, moved or returned", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := copyCStdioStreamFixture(t)
			if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(imports+"function result(): int64 { "+c.body+" }\n"), 0600); err != nil {
				t.Fatal(err)
			}
			source := cImportOptions(t, dir, filepath.Join(dir, "program")).Source
			source.Emit, source.Executable = "cpp", true
			if c.manual {
				source.CHeaders[0].Handles = []cppbindings.CHandlePolicy{{Type: "FILE", Release: cppbindings.CHandleManual}}
			}
			_, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
	for _, c := range []struct {
		name, body string
		manual     bool
	}{
		{"replaced live stream", `let f = tmpfile(); f = tmpfile(); fclose(f); return 0;`, true},
		{"embedded NUL", `let f = tmpfile(); const r = fputs("a\0b", f); fclose(f); return int64(r);`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := copyCStdioStreamFixture(t)
			if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(imports+"function result(): int64 { "+c.body+" }\n"), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			output := filepath.Join(dir, "trap")
			source := cImportOptions(t, dir, output).Source
			source.Emit, source.Executable = "cpp", true
			source.KoichiroIncludeDirs = []string{dir}
			if c.manual {
				source.CHeaders[0].Handles = []cppbindings.CHandlePolicy{{Type: "FILE", Release: cppbindings.CHandleManual}}
			}
			generated, err := sourcecompiler.GenerateChecked(ctx, source, nil)
			if err != nil {
				t.Fatal(err)
			}
			observed, err := nativefailstoptest.ObserveCPP(generated)
			if err != nil {
				t.Fatal(err)
			}
			cpp := filepath.Join(dir, "observed.cpp")
			if err := os.WriteFile(cpp, observed, 0600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", "-I"+dir, cpp, "-o", output).CombinedOutput(); err != nil {
				t.Fatalf("compile: %v %s", err, out)
			}
			if out, err := exec.CommandContext(ctx, output).CombinedOutput(); !nativefailstoptest.Stopped(err) || len(out) != 0 {
				t.Fatalf("expected a fail-stop: %q, %v", out, err)
			}
		})
	}
	// setvbuf keeps a caller-supplied buffer after the call returns, so a
	// direct import of its char * parameter is refused.
	t.Run("retained setvbuf buffer", func(t *testing.T) {
		dir := copyCStdioStreamFixture(t)
		contracts := filepath.Join(dir, "stdio.contracts.h")
		data, err := os.ReadFile(contracts)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, "// @contract setvbuf { borrows: $1 $2 }\n"...)
		if err := os.WriteFile(contracts, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(`import c { setvbuf } from "cstdio";
function result(): int64 { return 0; }
`), 0600); err != nil {
			t.Fatal(err)
		}
		source := cImportOptions(t, dir, filepath.Join(dir, "program")).Source
		source.Emit, source.Executable = "cpp", true
		_, err = sourcecompiler.Generate(context.Background(), source, nil)
		if err == nil || !strings.Contains(err.Error(), "unsupported C pointer char *") {
			t.Fatalf("got %v", err)
		}
	})
}
