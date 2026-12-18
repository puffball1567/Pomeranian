package nativerun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (Options, string, string) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("initial native-run profile")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	scratch := filepath.Join(root, "temporary programs")
	os.Mkdir(scratch, 0700)
	source := filepath.Join(root, "main.kirsrc")
	os.WriteFile(source, []byte("source fixture"), 0600)
	log := filepath.Join(root, "calls.jsonl")
	t.Setenv("POMEC_RUN_HELPER", "1")
	t.Setenv("POMEC_RUN_LOG", log)
	t.Setenv("TMPDIR", scratch)
	return Options{Build: nativebuild.Options{Source: sourcecompiler.Options{Frontend: self, SourceFile: source}, Koichiro: self, CXX: self, Optimize: 2}, BuildTimeout: 5 * time.Second}, scratch, log
}

func assertClean(t *testing.T, path string) {
	t.Helper()
	files, err := os.ReadDir(path)
	if err != nil || len(files) != 0 {
		t.Fatal("run scratch was retained", files, err)
	}
}

func TestRunForwardsArgumentsStreamsAndWorkingDirectory(t *testing.T) {
	o, scratch, calls := fixture(t)
	o.Args = []string{"-o", "literal output", "$(literal)", "--help"}
	var out, diag bytes.Buffer
	if err := Run(context.Background(), o, strings.NewReader("program input"), &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	var got struct {
		Args  []string
		Input string
		CWD   string
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err, out.String())
	}
	cwd, _ := os.Getwd()
	if !reflect.DeepEqual(got.Args, o.Args) || got.Input != "program input" || got.CWD != cwd || !strings.HasSuffix(diag.String(), "program diagnostics\n") {
		t.Fatal("process transport changed", got, diag.String())
	}
	data, _ := os.ReadFile(calls)
	var order []string
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var phase struct{ Phase string }
		json.Unmarshal(line, &phase)
		order = append(order, phase.Phase)
	}
	if !reflect.DeepEqual(order, []string{"frontend", "control", "check", "cxx", "program"}) {
		t.Fatal("program ran before a complete checked build", order)
	}
	assertClean(t, scratch)
}

func TestFailureExitAndDeadlineAlwaysClean(t *testing.T) {
	for _, mode := range []string{"frontend-fails", "checker-fails", "compiler-fails", "exit-seven", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			o, scratch, calls := fixture(t)
			t.Setenv("POMEC_RUN_CASE", mode)
			if mode == "deadline" {
				o.RunTimeout = 50 * time.Millisecond
			}
			var out, diag bytes.Buffer
			err := Run(context.Background(), o, nil, &out, &diag)
			if err == nil {
				t.Fatal("failed program/build accepted")
			}
			if mode == "exit-seven" {
				var exit *ProgramExit
				if !errors.As(err, &exit) || exit.Code != 7 {
					t.Fatal("program exit code lost", err)
				}
			}
			if mode == "deadline" && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("program deadline lost", err)
			}
			data, _ := os.ReadFile(calls)
			if strings.HasSuffix(mode, "fails") && bytes.Contains(data, []byte(`"Phase":"program"`)) {
				t.Fatal("program ran after an unsuccessful build")
			}
			assertClean(t, scratch)
		})
	}
}

func TestCanceledRunDoesNotBuild(t *testing.T) {
	o, scratch, calls := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Run(ctx, o, nil, &bytes.Buffer{}, &bytes.Buffer{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("tools ran for a canceled request")
	}
	assertClean(t, scratch)
}

func TestNoninteractiveDeadlineStopsDescendants(t *testing.T) {
	o, scratch, calls := fixture(t)
	t.Setenv("POMEC_RUN_CASE", "descendant")
	survival := filepath.Join(filepath.Dir(calls), "survived")
	t.Setenv("POMEC_RUN_SURVIVAL", survival)
	o.RunTimeout = 500 * time.Millisecond
	err := Run(context.Background(), o, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("deadline did not stop the process tree", err)
	}
	data, _ := os.ReadFile(calls)
	if !bytes.Contains(data, []byte(`"Phase":"descendant"`)) {
		t.Fatal("deadline fixture did not start its child")
	}
	time.Sleep(650 * time.Millisecond)
	if _, err = os.Stat(survival); !os.IsNotExist(err) {
		t.Fatal("a descendant survived cancellation")
	}
	assertClean(t, scratch)
}
